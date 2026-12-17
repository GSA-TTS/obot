//go:build e2e

package cg14

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/obot-platform/obot/apiclient/types"
	v1 "github.com/obot-platform/obot/pkg/storage/apis/obot.obot.ai/v1"
	"github.com/obot-platform/obot/pkg/system"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func TestCG14SharedCredentialIsolation(t *testing.T) {
	if !isolatedCase(t) {
		return
	}
	f := newFixture(t)
	assertCall(t, f.a, "first-a", "a", "initial")
	assertCall(t, f.b, "first-b", "b", "initial")
	f.assertShared(t)
	concurrentCalls(t, f)
	wrongOwner(t, f)
}

func concurrentCalls(t *testing.T, f *fixture) {
	t.Helper()
	for round := range 4 {
		release := make(chan struct{})
		f.r.mu.Lock()
		f.r.arrivals, f.r.release = make(chan struct{}, 2), release
		arrivals := f.r.arrivals
		f.r.mu.Unlock()
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		type outcome struct {
			expected string
			seen     observation
			err      error
		}
		results := make(chan outcome, 2)
		var wg sync.WaitGroup
		for _, item := range []struct {
			actor    *actor
			identity string
		}{{actor: f.a, identity: "a"}, {actor: f.b, identity: "b"}} {
			wg.Go(func() {
				seen, err := call(ctx, item.actor.session, fmt.Sprintf("parallel-%d-%s", round, item.identity))
				results <- outcome{expected: item.identity, seen: seen, err: err}
			})
		}
		overlapped := true
		for range 2 {
			select {
			case <-arrivals:
			case <-ctx.Done():
				overlapped = false
			}
		}
		close(release)
		wg.Wait()
		cancel()
		f.r.mu.Lock()
		f.r.arrivals, f.r.release = nil, nil
		f.r.mu.Unlock()
		if !overlapped {
			t.Fatal("calls did not overlap at the upstream receiver")
		}
		for range 2 {
			result := <-results
			if result.err != nil || !result.seen.Matched || result.seen.Identity != result.expected {
				t.Fatal("concurrent credential isolation failed")
			}
		}
	}
}

func wrongOwner(t *testing.T, f *fixture) {
	t.Helper()
	before := f.r.snapshot()
	path := "/api/vmcp-instances/" + f.a.connection.ID
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
		endpoint := path
		var body any
		if method == http.MethodPost {
			endpoint += "/configure"
			body = types.VMCPConfiguration{Components: map[string]map[string]string{f.vmcp.Components[0].ID: {credentialHeader: f.b.key}}}
		}
		resp, err := f.b.client.Request(t.Context(), method, endpoint, body, nil)
		if err != nil {
			t.Fatal("wrong-owner API transport failure")
		}
		if resp.Status != http.StatusForbidden && resp.Status != http.StatusNotFound {
			t.Fatalf("wrong-owner API denial status=%d", resp.Status)
		}
	}
	resp, err := f.b.client.Request(t.Context(), http.MethodPost, "/mcp-connect/"+f.a.connection.ID, initializeMessage(), map[string]string{"Accept": "application/json, text/event-stream"})
	if err != nil {
		t.Fatal("wrong-owner MCP transport failure")
	}
	if resp.Status != http.StatusForbidden && resp.Status != http.StatusNotFound {
		t.Fatalf("wrong-owner MCP denial status=%d", resp.Status)
	}
	after := f.r.snapshot()
	if after.Requests != before.Requests || after.Tools != before.Tools {
		t.Fatal("wrong-owner request reached upstream")
	}
	assertCall(t, f.a, "owner-still-valid", "a", "initial")
}

func initializeMessage() map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]string{"name": "cg14", "version": "1"}}}
}

func TestCG14RotationRetainedSession(t *testing.T) {
	if !isolatedCase(t) {
		return
	}
	f := newFixture(t)
	assertCall(t, f.a, "before-rotation", "a", "initial")
	connection, session := f.a.connection.ID, f.a.session
	started := time.Now()
	f.configure(t, f.a, f.rotated)
	reconciled := time.Since(started)
	attempt := 0
	waitUntil(t, "retained session rotation", func() bool {
		attempt++
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		seen, err := call(ctx, session, fmt.Sprintf("rotation-%d", attempt))
		if err != nil {
			t.Fatal("retained session failed during rotation; capture reproduction")
		}
		if !seen.Matched || seen.Identity != "a" {
			t.Fatal("rotation leaked or lost user identity")
		}
		if seen.Generation != "initial" && seen.Generation != "rotated" {
			t.Fatal("unexpected rotation generation")
		}
		return seen.Generation == "rotated"
	})
	if f.a.connection.ID != connection || f.a.session != session {
		t.Fatal("rotation replaced the tested connection/session")
	}
	t.Logf("rotation observed: reconcile_ms=%d first_new_ms=%d attempts=%d; test observation only, not revocation SLA", reconciled.Milliseconds(), time.Since(started).Milliseconds(), attempt)
	assertCall(t, f.a, "retained-after-rotation", "a", "rotated")
	fresh := *f.a
	fresh.session = connect(t, fresh.client, connection)
	assertCall(t, &fresh, "fresh-after-rotation", "a", "rotated")
	assertCall(t, f.b, "b-after-rotation", "b", "initial")
	f.assertShared(t)
}

func TestCG14CredentialRemovalLifecycle(t *testing.T) {
	for _, operation := range []string{"deconfigure", "empty-credential", "delete-connection", "revoke-access"} {
		t.Run(operation, func(t *testing.T) {
			if !isolatedCase(t) {
				return
			}
			f := newFixture(t)
			assertCall(t, f.a, "before-removal", "a", "initial")
			removeConfiguration(t, f, operation)
			before := f.r.snapshot()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			if _, err := call(ctx, f.a.session, "after-removal"); err == nil {
				t.Fatal("removed/revoked connection still executed a tool")
			}
			after := f.r.snapshot()
			if after.Tools != before.Tools || after.Requests != before.Requests {
				t.Fatal("removed/revoked connection forwarded an upstream request")
			}
			assertCall(t, f.b, "unaffected-b", "b", "initial")
			f.assertShared(t)
		})
	}
}

func removeConfiguration(t *testing.T, f *fixture, operation string) {
	t.Helper()
	path := "/api/vmcp-instances/" + f.a.connection.ID
	switch operation {
	case "deconfigure":
		request(t, f.a.client, http.MethodPost, path+"/deconfigure", map[string]any{}, nil)
	case "empty-credential":
		request(t, f.a.client, http.MethodPost, path+"/configure", types.VMCPConfiguration{Components: map[string]map[string]string{f.vmcp.Components[0].ID: {credentialHeader: ""}}}, nil)
	case "delete-connection":
		request(t, f.a.client, http.MethodDelete, path, nil, nil)
		waitUntil(t, "connection deletion", func() bool {
			var instance v1.VMCPInstance
			err := f.e.svcs.StorageClient.Get(t.Context(), kclient.ObjectKey{Namespace: system.DefaultNamespace, Name: f.a.connection.ID}, &instance)
			if err != nil && !apierrors.IsNotFound(err) {
				t.Fatal("connection deletion storage observation failed")
			}
			return apierrors.IsNotFound(err)
		})
		resp, err := f.a.client.Request(t.Context(), http.MethodGet, path, nil, nil)
		if err != nil || (resp.Status != http.StatusNotFound && resp.Status != http.StatusForbidden) {
			t.Fatal("deleted connection remained API-accessible")
		}
		return
	case "revoke-access":
		manifest := f.vmcp.VMCPManifest
		manifest.Profiles[0].Subjects = []types.Subject{{Type: types.SubjectTypeUser, ID: f.b.id}}
		request(t, f.e.admin, http.MethodPut, "/api/vmcps/"+f.vmcp.ID, manifest, nil)
		waitUntil(t, "access revocation", func() bool {
			resp, err := f.a.client.Request(t.Context(), http.MethodGet, path, nil, nil)
			return err == nil && (resp.Status == http.StatusForbidden || resp.Status == http.StatusNotFound)
		})
		return
	}
	waitUntil(t, "required configuration missing", func() bool {
		request(t, f.a.client, http.MethodGet, path, nil, &f.a.connection)
		return !f.a.connection.Status.Configured && len(f.a.connection.Status.MissingRequiredConfiguration) > 0
	})
}

// Separate CG19 response assertion; receiver isolation is tested above.
func TestCG14CG19MissingConfigurationChallenge(t *testing.T) {
	if !isolatedCase(t) {
		return
	}
	f := newFixture(t)
	removeConfiguration(t, f, "deconfigure")
	before := f.r.snapshot()
	resp, err := f.a.client.Request(t.Context(), http.MethodPost, "/mcp-connect/"+f.a.connection.ID, initializeMessage(), map[string]string{"Accept": "application/json, text/event-stream"})
	if err != nil {
		t.Fatal("configuration challenge transport failed")
	}
	if resp.Status != http.StatusUnauthorized || resp.Header.Get("WWW-Authenticate") == "" {
		t.Fatalf("configuration challenge: status=%d challenge_present=%t", resp.Status, resp.Header.Get("WWW-Authenticate") != "")
	}
	if f.r.snapshot().Requests != before.Requests {
		t.Fatal("unconfigured initialization reached upstream")
	}
}

func TestCG14ConcurrentConfiguration(t *testing.T) {
	if !isolatedCase(t) {
		return
	}
	f := newFixture(t)
	errors := make(chan error, 2)
	for _, key := range []string{f.a.key, f.rotated} {
		go func() {
			resp, err := f.a.client.Request(t.Context(), http.MethodPost, "/api/vmcp-instances/"+f.a.connection.ID+"/configure", types.VMCPConfiguration{Components: map[string]map[string]string{f.vmcp.Components[0].ID: {credentialHeader: key}}}, nil)
			if err == nil && (resp.Status < 200 || resp.Status >= 300) {
				err = fmt.Errorf("configuration status=%d", resp.Status)
			}
			errors <- err
		}()
	}
	for range 2 {
		if err := <-errors; err != nil {
			t.Fatal("concurrent configuration failed; preserve status evidence")
		}
	}
	// Explicit final write defines the expected generation, not an assumed ordering
	// of simultaneous writes. Re-read the previous reconciled hash first.
	request(t, f.a.client, http.MethodGet, "/api/vmcp-instances/"+f.a.connection.ID, nil, &f.a.connection)
	request(t, f.a.client, http.MethodPost, "/api/vmcp-instances/"+f.a.connection.ID+"/deconfigure", map[string]any{}, nil)
	waitUntil(t, "concurrent reset", func() bool {
		request(t, f.a.client, http.MethodGet, "/api/vmcp-instances/"+f.a.connection.ID, nil, &f.a.connection)
		return !f.a.connection.Status.Configured
	})
	f.configure(t, f.a, f.rotated)
	assertCall(t, f.a, "concurrent-final-a", "a", "rotated")
	assertCall(t, f.b, "concurrent-unaffected-b", "b", "initial")
}
