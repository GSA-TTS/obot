package mcpgateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/obot-platform/mmmcp"
	mmmcpconfig "github.com/obot-platform/mmmcp/config"
	"github.com/obot-platform/obot/apiclient/types"
	"github.com/obot-platform/obot/pkg/api"
	"github.com/obot-platform/obot/pkg/mcp"
	"github.com/obot-platform/obot/pkg/storage"
	v1 "github.com/obot-platform/obot/pkg/storage/apis/obot.obot.ai/v1"
	"github.com/obot-platform/obot/pkg/system"
	"github.com/stretchr/testify/require"
	kuser "k8s.io/apiserver/pkg/authentication/user"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
)

// This exercises real receiver/proxy/composite/proxy HTTP stages. System-server
// fixtures avoid owner routing and JWT middleware; live vMCP acceptance is still
// required and this is not a complete gateway authorization/lifecycle test.
func TestCG28RejectionAcrossProxyCompositeProxy(t *testing.T) {
	var denied, accepted atomic.Int32
	var reject atomic.Bool
	reject.Store(true)
	server := gomcp.NewServer(&gomcp.Implementation{Name: "receiver", Version: "test"}, nil)
	transport := gomcp.NewStreamableHTTPHandler(func(*http.Request) *gomcp.Server { return server }, &gomcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-CG28-Gateway") != "test-only-fixed-value" {
			t.Error("configured fixed header did not reach receiver")
		}
		if reject.Load() {
			denied.Add(1)
			w.Header().Set("X-Untrusted-Diagnostic", "untrusted-receiver-value")
			http.Error(w, "untrusted-receiver-body", http.StatusForbidden)
			return
		}
		accepted.Add(1)
		transport.ServeHTTP(w, r)
	}))
	t.Cleanup(receiver.Close)
	storage := newMCPProxyTestStorage()
	inner := newSessionProxyTestHandler(t, storage, receiver.URL)
	t.Cleanup(inner.mcpSessionManager.Close)
	var configured v1.SystemMCPServer
	require.NoError(t, storage.Get(t.Context(), kclient.ObjectKey{Namespace: system.DefaultNamespace, Name: "sms1sessiontest"}, &configured))
	configured.Spec.Manifest.Config = []types.MCPConfig{{Key: "X-CG28-Gateway", Usage: types.Header, Value: "test-only-fixed-value"}}
	require.NoError(t, storage.Update(t.Context(), &configured))
	componentServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.SetPathValue("mcp_id", configured.Name)
		err := inner.Proxy(api.Context{
			Request: r, ResponseWriter: w, Storage: storage,
			User: &kuser.DefaultInfo{UID: "42", Groups: []string{types.GroupAuthenticated, types.GroupCompositeMCP}, Extra: map[string][]string{"authorized_mcp_ids": {configured.Name}}},
		})
		if err != nil {
			t.Error("component proxy failed before upstream assertion")
			http.Error(w, "test routing failure", http.StatusInternalServerError)
		}
	}))
	t.Cleanup(componentServer.Close)
	composite, err := NewHandler(t.Context(), nil, nil, nil, nil, "", "", "", nil, nil, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, composite.Close()) })
	var cfg atomic.Pointer[mmmcpconfig.Config]
	cfg.Store(&mmmcpconfig.Config{Servers: []mmmcpconfig.Server{{Name: "component", URL: componentServer.URL, DiscoveryRevision: "reject"}}})
	frontend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		composite.composite.HTTPHandler().ServeHTTP(w, r.WithContext(mmmcp.ContextWithConfig(r.Context(), cfg.Load())))
	}))
	t.Cleanup(frontend.Close)
	outerStorage := newMCPProxyTestStorage()
	outer := newSessionProxyTestHandler(t, outerStorage, frontend.URL)
	t.Cleanup(outer.mcpSessionManager.Close)
	response := cg28InitializeRequest(t, outer, outerStorage)
	require.Equal(t, http.StatusBadGateway, response.Code)
	require.Empty(t, response.Header().Get("WWW-Authenticate"))
	require.NotContains(t, response.Body.String(), "untrusted-receiver")
	require.NotContains(t, response.Body.String(), "test-only-fixed-value")
	require.Empty(t, response.Header().Get("X-Untrusted-Diagnostic"))
	require.Positive(t, denied.Load())
	require.Zero(t, accepted.Load())

	// A new configuration revision bypasses the failed-discovery cache without
	// changing credentials. This is local recovery, not a rotation-bound promise.
	reject.Store(false)
	cfg.Store(&mmmcpconfig.Config{Servers: []mmmcpconfig.Server{{Name: "component", URL: componentServer.URL, DiscoveryRevision: "restore"}}})
	restored := cg28InitializeRequest(t, outer, outerStorage)
	require.Equal(t, http.StatusOK, restored.Code)
	require.Positive(t, accepted.Load())
}

// Unlike session-proxy fixtures that use a permissive upstream, the real MCP
// composite requires protocol media headers after successful discovery.
func cg28InitializeRequest(t *testing.T, handler *Handler, client storage.Client) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "https://obot.example/mcp-connect/sms1sessiontest", strings.NewReader(
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"cg28-test","version":"1"}}}`))
	r.SetPathValue("mcp_id", "sms1sessiontest")
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	w := httptest.NewRecorder()
	require.NoError(t, handler.Proxy(api.Context{
		Request:        r,
		ResponseWriter: w,
		Storage:        client,
		APIBaseURL:     "https://obot.example/api",
		User:           &kuser.DefaultInfo{UID: "42", Groups: []string{types.GroupAuthenticated, types.GroupCompositeMCP}},
	}))
	return w
}

func TestCG28InternalRejectionRetainsStatusAndSanitizes(t *testing.T) {
	for _, internal := range []bool{false, true} {
		response := &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{"X-Untrusted": {"diagnostic"}}, Body: io.NopCloser(strings.NewReader("diagnostic"))}
		rewriteUpstreamRejectionResponse(response, mcp.ServerConfig{HasFixedHeaders: true}, internal)
		want := http.StatusBadGateway
		if internal {
			want = http.StatusForbidden
		}
		require.Equal(t, want, response.StatusCode)
		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.NotContains(t, string(body), "diagnostic")
		require.Contains(t, string(body), "administrator")
		require.Empty(t, response.Header.Get("X-Untrusted"))
		require.Empty(t, response.Header.Get("WWW-Authenticate"))
	}
}

func TestCG28ScopeChallengeIsNotRewritten(t *testing.T) {
	response := &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{"Www-Authenticate": {`Bearer error="insufficient_scope", scope="read"`}}, Body: io.NopCloser(strings.NewReader("oauth"))}
	rewriteUpstreamRejectionResponse(response, mcp.ServerConfig{HasFixedHeaders: true}, false)
	require.Equal(t, http.StatusForbidden, response.StatusCode)
	require.NotEmpty(t, response.Header.Get("WWW-Authenticate"))
	require.NoError(t, response.Body.Close())
}
