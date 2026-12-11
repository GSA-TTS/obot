package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/obot-platform/mmmcp/component"
)

func TestCG28UpstreamRejectionGuidance(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cfg   ServerConfig
		admin bool
	}{
		{name: "unknown"},
		{name: "fixed", cfg: ServerConfig{HasFixedHeaders: true}, admin: true},
		{name: "user", cfg: ServerConfig{PassthroughHeaderNames: []string{"X-User"}}},
		{name: "mixed", cfg: ServerConfig{HasFixedHeaders: true, PassthroughHeaderNames: []string{"X-User"}}},
		{name: "untrusted header values", cfg: ServerConfig{Headers: []string{"X-Fixed=test-only-value"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cause := fmt.Errorf("untrusted wrapper: %w", &component.HTTPError{StatusCode: http.StatusForbidden})
			err := WithUpstreamRejectionContext(cause, tc.cfg)
			message, ok := UpstreamRejectionResponse(err)
			if !ok || strings.Contains(message, "untrusted") || strings.Contains(message, "test-only-value") {
				t.Fatal("unsafe rejection response")
			}
			if strings.Contains(message, "administrator") != tc.admin {
				t.Fatal("incorrect ownership guidance")
			}
			var typed *component.HTTPError
			if !errors.As(err, &typed) || typed.StatusCode != http.StatusForbidden {
				t.Fatal("lost rejection ancestry")
			}
		})
	}
}

func TestCG28RejectionDoesNotReplaceOAuthOrTransportErrors(t *testing.T) {
	for _, err := range []error{
		&component.AuthorizationError{StatusCode: http.StatusUnauthorized},
		&component.AuthorizationError{StatusCode: http.StatusForbidden, ErrorCode: "insufficient_scope"},
		&net.DNSError{Err: "test DNS failure"},
		errors.New("test TLS failure"),
		&component.HTTPError{StatusCode: http.StatusServiceUnavailable},
	} {
		if WithUpstreamRejectionContext(err, ServerConfig{HasFixedHeaders: true}) != err {
			t.Fatal("changed unrelated error")
		}
		if _, ok := UpstreamRejectionResponse(err); ok {
			t.Fatal("unrelated error became plain rejection")
		}
	}
}

func TestCG28FixedHeaderProvenanceIsNotSerialized(t *testing.T) {
	data, err := json.Marshal(ServerConfig{HasFixedHeaders: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "FixedHeaders") {
		t.Fatal("internal provenance must not be serialized")
	}
}

func TestCG28JoinedRejectionIsNotAnOAuthOnlyFailure(t *testing.T) {
	err := errors.Join(
		&component.AuthorizationError{StatusCode: http.StatusForbidden, ErrorCode: "insufficient_scope"},
		&component.HTTPError{StatusCode: http.StatusForbidden},
	)
	message, rejected := UpstreamRejectionResponse(err)
	if !rejected || message != upstreamRejectionMessage {
		t.Fatal("joined plain rejection must use neutral controlled response")
	}
	if len(component.AuthorizationErrors(err)) != 1 {
		t.Fatal("classification must not discard underlying OAuth ancestry")
	}
}
