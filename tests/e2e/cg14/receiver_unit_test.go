//go:build e2e

package cg14

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/obot-platform/obot/apiclient/types"
)

func TestCG14ReceiverHarnessSnapshotClearsOmittedStatus(t *testing.T) {
	instance := types.VMCPInstance{Status: types.VMCPInstanceStatus{Configured: true, MissingRequiredConfiguration: []string{"old"}}}
	if err := decodeSnapshot([]byte(`{"status":{"missingRequiredConfiguration":["required"]}}`), &instance); err != nil {
		t.Fatal(err)
	}
	if instance.Status.Configured || len(instance.Status.MissingRequiredConfiguration) != 1 || instance.Status.MissingRequiredConfiguration[0] != "required" {
		t.Fatal("snapshot retained old configured status")
	}
	if err := decodeSnapshot([]byte(`{"status":{"configured":true}}`), &instance); err != nil {
		t.Fatal(err)
	}
	if !instance.Status.Configured || len(instance.Status.MissingRequiredConfiguration) != 0 {
		t.Fatal("snapshot retained omitted missing configuration")
	}
}

func TestCG14ReceiverSecretFreeObservations(t *testing.T) {
	r := newReceiver(map[string]observation{"synthetic-a": {Identity: "a", Generation: "initial"}})
	for _, tc := range []struct {
		name    string
		values  []string
		matched bool
	}{
		{name: "matching", values: []string{"synthetic-a"}, matched: true},
		{name: "missing"},
		{name: "unknown", values: []string{"synthetic-other"}},
		{name: "duplicate", values: []string{"synthetic-a", "synthetic-a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seen := r.record(tc.name, tc.values)
			if seen.Matched != tc.matched {
				t.Fatal("unexpected match boolean")
			}
			data, err := json.Marshal(r.snapshot())
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(data), "synthetic-") {
				t.Fatal("observation disclosed credential")
			}
		})
	}
}

func TestCG14ReceiverConcurrentRecording(t *testing.T) {
	r := newReceiver(map[string]observation{"synthetic-a": {Identity: "a"}, "synthetic-b": {Identity: "b"}})
	var wg sync.WaitGroup
	for _, id := range []string{"a", "b"} {
		wg.Go(func() {
			for range 20 {
				r.record(id, []string{"synthetic-" + id})
			}
		})
	}
	wg.Wait()
	s := r.snapshot()
	if s.Tools != 40 || s.Observations["a"].Identity != "a" || s.Observations["b"].Identity != "b" {
		t.Fatal("concurrent observation mismatch")
	}
}

func TestCG14ReceiverRejectsInvalidInput(t *testing.T) {
	r := newReceiver(nil)
	for _, body := range []string{"{", `{"id":1,"method":"tools/call","params":{"name":"observe","arguments":{"call_id":"../bad"}}}`} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status=%d", w.Code)
		}
	}
	if r.snapshot().Tools != 0 {
		t.Fatal("invalid input executed a tool")
	}
}
