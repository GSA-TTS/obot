package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/obot-platform/mmmcp/component"
	"github.com/obot-platform/obot/apiclient/types"
	"github.com/obot-platform/obot/pkg/api"
	"github.com/obot-platform/obot/pkg/mcp"
	v1 "github.com/obot-platform/obot/pkg/storage/apis/obot.obot.ai/v1"
	"github.com/stretchr/testify/require"
)

type cg28RejectingAuthChecker struct{}

func (cg28RejectingAuthChecker) CheckForMCPAuth(_ api.Context, _ v1.MCPServer, _ mcp.ServerConfig, _, _, _ string) (string, error) {
	return "", fmt.Errorf("untrusted diagnostic wrapper: %w", &component.HTTPError{StatusCode: http.StatusForbidden})
}

func TestCG28GetOAuthURLReturnsControlledRejection(t *testing.T) {
	vmcp, instance, selected, unrelated := vmcpActionObjects("vmcp1cg28", "user-cg28", "component-a", false)
	manager, storage, gateway := newVMCPActionSessionManager(t, vmcp, instance, selected, unrelated)
	t.Cleanup(manager.Close)
	r := httptest.NewRequest(http.MethodGet, "/api/vmcps/"+vmcp.Name+"/oauth-url", nil)
	r.SetPathValue("vmcp_id", vmcp.Name)
	w := httptest.NewRecorder()
	err := (&MCPHandler{mcpSessionManager: manager, mcpOAuthChecker: cg28RejectingAuthChecker{}}).GetOAuthURL(api.Context{
		Request: r, ResponseWriter: w, Storage: storage, GatewayClient: gateway, User: testUser("user-cg28"),
	})
	var response *types.ErrHTTP
	require.ErrorAs(t, err, &response)
	require.Equal(t, http.StatusBadGateway, response.Code)
	require.NotContains(t, response.Error(), "untrusted")
	require.Empty(t, w.Header().Get("WWW-Authenticate"))
	require.Empty(t, w.Body.String())
}
