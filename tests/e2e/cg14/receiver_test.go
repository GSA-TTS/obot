//go:build e2e

package cg14

import (
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"sync"
)

// Catalog normalization uppercases header configuration keys. Use that exact
// key for the vMCP policy and connection configuration; HTTP matching remains
// case-insensitive.
const (
	credentialHeader = "X-CG14-CREDENTIAL"
)

type observation struct {
	Identity   string `json:"identity"`
	Generation string `json:"generation"`
	Present    bool   `json:"present"`
	Matched    bool   `json:"matched"`
}

type receiverSnapshot struct {
	Requests     int
	Tools        int
	WriteErrors  int
	Observations map[string]observation
}

// Synthetic values exist only in the fixture's private lookup; observations never
// retain values, headers, hashes, bodies or sessions.
type receiver struct {
	mu           sync.Mutex
	credentials  map[string]observation
	requests     int
	writeErrors  int
	tools        int
	observations map[string]observation
	arrivals     chan struct{}
	release      <-chan struct{}
}

func newReceiver(credentials map[string]observation) *receiver {
	return &receiver{credentials: credentials, observations: map[string]observation{}}
}

func (r *receiver) snapshot() receiverSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	observations := make(map[string]observation, len(r.observations))
	maps.Copy(observations, r.observations)
	return receiverSnapshot{Requests: r.requests, Tools: r.tools, WriteErrors: r.writeErrors, Observations: observations}
}

func (r *receiver) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path != "/mcp" {
		http.NotFound(w, req)
		return
	}
	r.mu.Lock()
	r.requests++
	r.mu.Unlock()
	if req.Method == http.MethodDelete {
		w.WriteHeader(http.StatusOK)
		return
	}
	if req.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var message struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
		Params struct {
			ProtocolVersion string `json:"protocolVersion"`
			Name            string `json:"name"`
			Arguments       struct {
				CallID string `json:"call_id"`
			} `json:"arguments"`
		} `json:"params"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, req.Body, 64<<10))
	if err := decoder.Decode(&message); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if len(message.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	var result any
	switch message.Method {
	case "initialize":
		result = map[string]any{"protocolVersion": message.Params.ProtocolVersion, "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]string{"name": "cg14-synthetic", "version": "1"}}
	case "ping":
		result = map[string]any{}
	case "tools/list":
		result = map[string]any{"tools": []any{map[string]any{"name": "observe", "description": "Return opaque credential identity", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"call_id": map[string]string{"type": "string"}}, "required": []string{"call_id"}, "additionalProperties": false}}}}
	case "tools/call":
		if message.Params.Name != "observe" || !validCallID(message.Params.Arguments.CallID) {
			http.Error(w, "invalid tool call", http.StatusBadRequest)
			return
		}
		seen := r.record(message.Params.Arguments.CallID, req.Header.Values(credentialHeader))
		r.mu.Lock()
		arrivals, release := r.arrivals, r.release
		r.mu.Unlock()
		if arrivals != nil {
			select {
			case arrivals <- struct{}{}:
			case <-req.Context().Done():
				return
			}
			select {
			case <-release:
			case <-req.Context().Done():
				return
			}
		}
		text, err := json.Marshal(seen)
		if err != nil {
			http.Error(w, "encode observation", http.StatusInternalServerError)
			return
		}
		result = map[string]any{"content": []any{map[string]string{"type": "text", "text": string(text)}}}
	default:
		http.Error(w, "unsupported method", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": message.ID, "result": result}); err != nil {
		// Headers are committed; retain a count rather than logging response data.
		r.mu.Lock()
		r.writeErrors++
		r.mu.Unlock()
		return
	}
}

func validCallID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	return strings.Trim(id, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_") == ""
}

func (r *receiver) record(id string, values []string) observation {
	r.mu.Lock()
	defer r.mu.Unlock()
	seen := observation{Present: len(values) > 0 && values[0] != ""}
	if len(values) == 1 {
		if expected, ok := r.credentials[values[0]]; ok {
			seen = expected
			seen.Present, seen.Matched = true, true
		}
	}
	r.tools++
	r.observations[id] = seen
	return seen
}
