package mcpgateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/obot-platform/obot/apiclient/types"
	"github.com/obot-platform/obot/pkg/api"
	"github.com/obot-platform/obot/pkg/storage"
	v1 "github.com/obot-platform/obot/pkg/storage/apis/obot.obot.ai/v1"
	storagescheme "github.com/obot-platform/obot/pkg/storage/scheme"
	"github.com/obot-platform/obot/pkg/system"
	vmcpconfig "github.com/obot-platform/obot/pkg/vmcp"
	"github.com/stretchr/testify/require"
	"k8s.io/apiserver/pkg/authentication/user"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestVMCPProxyChallengesMissingConfigurationBeforeAggregate(t *testing.T) {
	client := storage.Client(fake.NewClientBuilder().WithScheme(storagescheme.Scheme).
		WithIndex(&v1.VMCPInstance{}, "spec.manifest.vmcpID", func(obj kclient.Object) []string {
			return []string{obj.(*v1.VMCPInstance).Spec.Manifest.VMCPID}
		}).
		WithIndex(&v1.VMCPInstance{}, "spec.userID", func(obj kclient.Object) []string {
			return []string{obj.(*v1.VMCPInstance).Spec.UserID}
		}).Build())
	vmcp := &v1.VMCP{
		Name: "vmcp1missing", Namespace: system.DefaultNamespace,
		Spec: v1.VMCPSpec{
			UserID: "1",
			Manifest: types.VMCPManifest{
				Components: []types.VMCPComponent{{ID: "keyed", Name: "Keyed"}},
			},
		},
	}
	instance := &v1.VMCPInstance{
		Name: "vmcpi1missing", Namespace: system.DefaultNamespace,
		Spec: v1.VMCPInstanceSpec{
			UserID: "1", Manifest: types.VMCPInstanceManifest{VMCPID: vmcp.Name},
		},
		Status: v1.VMCPInstanceStatus{
			ConfigurationCheckHash:       vmcpconfig.ConfigurationCheckHash(vmcp.Spec.Manifest.Components, ""),
			MissingRequiredConfiguration: []string{"keyed.token"},
		},
	}
	require.NoError(t, client.Create(t.Context(), vmcp))
	require.NoError(t, client.Create(t.Context(), instance))
	handler := newSessionProxyTestHandler(t, client, "https://unused.example.test/mcp")
	for _, id := range []string{vmcp.Name, instance.Name} {
		req := httptest.NewRequest(http.MethodPost, "https://obot.example/mcp-connect/"+id,
			strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`))
		req.SetPathValue("mcp_id", id)
		recorder := httptest.NewRecorder()
		requestContext := api.Context{
			Request: req, ResponseWriter: recorder, Storage: client,
			APIBaseURL: "https://obot.example/api",
			User:       &user.DefaultInfo{UID: "1", Groups: []string{types.GroupAuthenticated}},
		}
		_, resolveErr := handler.ensureServerIsDeployed(requestContext)
		require.ErrorIs(t, resolveErr, errMCPServerRequiresConfiguration)
		require.Equal(t, http.StatusUnauthorized, recorder.Code, recorder.Body.String())
		recorder = httptest.NewRecorder()
		requestContext.ResponseWriter = recorder
		err := handler.Proxy(requestContext)
		require.NoError(t, err)
		require.Equal(t, http.StatusUnauthorized, recorder.Code)
		require.Contains(t, recorder.Header().Get("WWW-Authenticate"), "/mcp-connect/"+id)
		require.Equal(t, "MCP server requires configuration\n", recorder.Body.String())
	}
}

func TestVMCPCompositeLoopbackURLsPreservesVMCPID(t *testing.T) {
	const (
		serverURL     = "https://obot.example.com/"
		vmcpID        = "vmcp1shared"
		internalBase  = "http://obot.obot-system.svc.cluster.local"
		wantPublicURL = "https://obot.example.com/mcp-connect-composite/vmcp1shared"
		wantTargetURL = "http://obot.obot-system.svc.cluster.local/mcp-connect-composite/vmcp1shared"
	)

	audienceURL, targetURL := compositeLoopbackURLs(serverURL, vmcpID, func(_ string) string {
		return internalBase + "/mcp-connect-composite/" + vmcpID
	})
	if audienceURL != wantPublicURL {
		t.Fatalf("vMCP composite audience URL = %q, want %q", audienceURL, wantPublicURL)
	}
	if targetURL != wantTargetURL {
		t.Fatalf("vMCP composite target URL = %q, want %q", targetURL, wantTargetURL)
	}
}
