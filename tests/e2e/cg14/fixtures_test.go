//go:build e2e

package cg14

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	gomcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/obot-platform/obot/apiclient/types"
	v1 "github.com/obot-platform/obot/pkg/storage/apis/obot.obot.ai/v1"
	"github.com/obot-platform/obot/pkg/system"
	"github.com/obot-platform/obot/tests/e2e/harness"
)

type actor struct {
	id         string
	client     *harness.Client
	connection types.VMCPInstance
	key        string
	session    *gomcp.ClientSession
}

type fixture struct {
	e             *environment
	r             *receiver
	vmcp          types.VMCP
	a, b          *actor
	rotated       string
	administrator string
}

func request(t *testing.T, c *harness.Client, method, path string, body, out any) *harness.Response {
	t.Helper()
	resp, err := c.Request(t.Context(), method, path, body, nil)
	if err != nil {
		t.Fatal("API transport failed")
	}
	if resp.Status < 200 || resp.Status >= 300 {
		// Endpoint shape is safe; response bodies may echo credential-bearing input.
		endpoint := "resource"
		if path == "/api/local-auth/users" {
			endpoint = "local-auth-user-create"
		}
		if path == "/api/mcp-catalogs/default/entries" {
			endpoint = "catalog-entry-create"
		}
		if path == "/api/vmcps" {
			endpoint = "vmcp-create"
		}
		if path == "/api/vmcp-instances" {
			endpoint = "connection-create"
		}
		// Report only fixed source-defined fragments, never the body, user IDs,
		// URLs, credentials or dynamic validation arguments.
		var categories []string
		for _, fragment := range []string{
			"failed to read VMCP manifest", "invalid VMCP manifest",
			"required configuration", "cannot be prohibited",
			"requires administrator OAuth configuration", "invalid subject",
			"server-assigned", "displayName is required", "duplicate component",
			"configuration key", "invalid policy", "fixed policy",
			"invalid VMCP secret binding", "get component catalog entry",
			"access denied", "unknown tool component", "invalid character",
			"cannot unmarshal", "unexpected end of JSON", "invalid group",
		} {
			if strings.Contains(string(resp.Body), fragment) {
				categories = append(categories, fragment)
			}
		}
		t.Fatalf("API request failed: endpoint=%s method=%s status=%d categories=%v body_bytes=%d", endpoint, method, resp.Status, categories, len(resp.Body))
	}
	if out != nil {
		// API statuses use omitempty. Decode a complete fresh snapshot: omitted
		// false/empty fields must not retain values from the preceding response.
		if err := decodeSnapshot(resp.Body, out); err != nil {
			t.Fatal("API response decode failed")
		}
	}
	return resp
}

func decodeSnapshot(body []byte, out any) error {
	value := reflect.ValueOf(out)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return errors.New("snapshot destination must be a nonnil pointer")
	}
	fresh := reflect.New(value.Elem().Type())
	if err := json.Unmarshal(body, fresh.Interface()); err != nil {
		return err
	}
	value.Elem().Set(fresh.Elem())
	return nil
}

func newActor(t *testing.T, e *environment, alias string) *actor {
	t.Helper()
	// Initial-owner provisioning confines the provider to its owner's domain.
	// Reuse that synthetic domain rather than widening the authentication policy.
	_, domain, ok := strings.Cut(harness.AdminEmail, "@")
	if !ok || domain == "" {
		t.Fatal("synthetic owner domain missing")
	}
	email, password := alias+"-"+harness.RandomSuffix()+"@"+domain, "Cg14-Password!"+harness.RandomSuffix()
	request(t, e.admin, http.MethodPost, "/api/local-auth/users", map[string]any{"email": email, "password": password, "requirePasswordChange": false}, nil)
	c, err := harness.Login(t.Context(), e.url, email, password)
	if err != nil {
		t.Fatal("synthetic user login failed")
	}
	var me types.User
	request(t, c, http.MethodGet, "/api/me", nil, &me)
	if me.ID == "" || me.Role&types.RoleAdmin != 0 || me.Role&types.RoleOwner != 0 {
		t.Fatal("expected distinct non-administrator user")
	}
	return &actor{id: me.ID, client: c, key: "cg14-" + harness.RandomSuffix() + harness.RandomSuffix()}
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	e := startEnvironment(t)
	f := &fixture{e: e, a: newActor(t, e, "a"), b: newActor(t, e, "b"), rotated: "cg14-" + harness.RandomSuffix() + harness.RandomSuffix(), administrator: "cg14-" + harness.RandomSuffix() + harness.RandomSuffix()}
	if f.a.id == f.b.id {
		t.Fatal("users are not distinct")
	}
	f.r = newReceiver(map[string]observation{f.a.key: {Identity: "a", Generation: "initial"}, f.b.key: {Identity: "b", Generation: "initial"}, f.rotated: {Identity: "a", Generation: "rotated"}, f.administrator: {Identity: "administrator", Generation: "initial"}})
	upstream := httptest.NewServer(f.r)
	t.Cleanup(upstream.Close)
	var entry types.MCPServerCatalogEntry
	request(t, e.admin, http.MethodPost, "/api/mcp-catalogs/default/entries", types.MCPServerCatalogEntryManifest{
		Name: "cg14-" + harness.RandomSuffix(), Runtime: types.RuntimeRemote,
		RemoteConfig: &types.RemoteCatalogConfig{FixedURL: upstream.URL + "/mcp"},
		// Catalog fields declare required inputs; the vMCP component policy below
		// makes this field userAllowed on the deployed shared server.
		Config: []types.MCPConfig{{Name: "Synthetic individual credential", Key: credentialHeader, Usage: types.Header, Required: true, Sensitive: true}},
	}, &entry)
	if len(entry.Manifest.Config) != 1 || entry.Manifest.Config[0].Key != credentialHeader {
		t.Fatal("catalog header declaration and vMCP policy key differ after normalization")
	}
	request(t, e.admin, http.MethodPost, "/api/mcp-catalogs/default/access-control-rules", types.AccessControlRuleManifest{
		DisplayName: "CG14 synthetic access", Subjects: []types.Subject{{Type: types.SubjectTypeUser, ID: f.a.id}, {Type: types.SubjectTypeUser, ID: f.b.id}},
		Resources: []types.Resource{{Type: types.ResourceTypeMCPServerCatalogEntry, ID: entry.ID}},
	}, nil)
	var owner types.User
	request(t, e.admin, http.MethodGet, "/api/me", nil, &owner)
	if owner.ID == "" {
		t.Fatal("administrator canary identity missing")
	}
	request(t, e.admin, http.MethodPost, "/api/vmcps", types.VMCPManifest{
		DisplayName: "CG14 shared", Components: []types.VMCPComponent{{Name: "receiver", MCPCatalogID: system.DefaultCatalog, MCPServerCatalogEntryID: entry.ID, Configuration: []types.VMCPConfigurationPolicy{{Key: credentialHeader, Policy: types.VMCPConfigurationPolicyUserAllowed}}}},
		Profiles: []types.VMCPProfile{
			{Name: "participants", Subjects: []types.Subject{{Type: types.SubjectTypeUser, ID: f.a.id}, {Type: types.SubjectTypeUser, ID: f.b.id}}, Permissions: types.VMCPProfilePermissions{AllowAllComponents: true}},
			// Administrative management rights do not implicitly grant connection
			// consumption. Grant only the explicit synthetic fallback-canary owner.
			{Name: "administrator-canary", Subjects: []types.Subject{{Type: types.SubjectTypeUser, ID: owner.ID}}, Permissions: types.VMCPProfilePermissions{AllowAllComponents: true}},
		},
	}, &f.vmcp)
	if len(f.vmcp.Components) != 1 || f.vmcp.Components[0].ForceSingleUser {
		t.Fatal("expected one shared component")
	}
	// The administrator has a separate connection credential. This supplies a
	// concrete fallback canary without inserting any user value in shared config.
	admin := &actor{id: owner.ID, client: e.admin}
	request(t, e.admin, http.MethodPost, "/api/vmcp-instances", types.VMCPInstanceManifest{VMCPID: f.vmcp.ID}, &admin.connection)
	f.configure(t, admin, f.administrator)
	for _, a := range []*actor{f.a, f.b} {
		waitUntil(t, "profile access", func() bool {
			resp, err := a.client.Request(t.Context(), http.MethodGet, "/api/vmcps/"+f.vmcp.ID, nil, nil)
			return err == nil && resp.Status == http.StatusOK
		})
		request(t, a.client, http.MethodPost, "/api/vmcp-instances", types.VMCPInstanceManifest{VMCPID: f.vmcp.ID}, &a.connection)
		f.configure(t, a, a.key)
		request(t, a.client, http.MethodPost, "/api/vmcps/"+f.vmcp.ID+"/launch", map[string]any{}, nil)
		waitUntil(t, "vMCP tools available", func() bool {
			resp, err := a.client.Request(t.Context(), http.MethodGet, "/api/vmcps/"+f.vmcp.ID+"/tools", nil, nil)
			if err != nil || resp.Status != http.StatusOK {
				return false
			}
			var tools []types.MCPServerTool
			return json.Unmarshal(resp.Body, &tools) == nil && len(tools) > 0
		})
		a.session = connect(t, a.client, a.connection.ID)
	}
	admin.session = connect(t, e.admin, admin.connection.ID)
	assertCall(t, admin, "administrator-canary", "administrator", "initial")
	if f.a.connection.ID == f.b.connection.ID {
		t.Fatal("connections are not distinct")
	}
	f.assertShared(t)
	return f
}

func (f *fixture) configure(t *testing.T, a *actor, key string) {
	t.Helper()
	previous := a.connection.Status.UserConfigurationHash
	request(t, a.client, http.MethodPost, "/api/vmcp-instances/"+a.connection.ID+"/configure", types.VMCPConfiguration{Components: map[string]map[string]string{f.vmcp.Components[0].ID: {credentialHeader: key}}}, nil)
	waitUntil(t, "configuration reconciliation", func() bool {
		request(t, a.client, http.MethodGet, "/api/vmcp-instances/"+a.connection.ID, nil, &a.connection)
		return a.connection.Status.Configured && a.connection.Status.UserConfigurationHash != previous
	})
}

func connect(t *testing.T, c *harness.Client, id string) *gomcp.ClientSession {
	t.Helper()
	client := gomcp.NewClient(&gomcp.Implementation{Name: "cg14", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &gomcp.StreamableClientTransport{Endpoint: c.BaseURL + "/mcp-connect/" + id, HTTPClient: c.HTTP, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal("vMCP session initialization failed")
	}
	t.Cleanup(func() {
		if err := session.Close(); err != nil {
			t.Error("session close failed")
		}
	})
	return session
}

func call(ctx context.Context, session *gomcp.ClientSession, id string) (observation, error) {
	result, err := session.CallTool(ctx, &gomcp.CallToolParams{Name: "observe", Arguments: map[string]any{"call_id": id}})
	if err != nil {
		return observation{}, err
	}
	if result.IsError || len(result.Content) != 1 {
		return observation{}, errors.New("invalid tool result")
	}
	text, ok := result.Content[0].(*gomcp.TextContent)
	if !ok {
		return observation{}, errors.New("unexpected content type")
	}
	var seen observation
	err = json.Unmarshal([]byte(text.Text), &seen)
	return seen, err
}

func assertCall(t *testing.T, a *actor, id, identity, generation string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	seen, err := call(ctx, a.session, id)
	if err != nil {
		t.Fatal("vMCP tool call failed")
	}
	if !seen.Present || !seen.Matched || seen.Identity != identity || seen.Generation != generation {
		t.Fatalf("credential isolation mismatch: %+v", seen)
	}
}

func (f *fixture) assertShared(t *testing.T) {
	t.Helper()
	var list v1.MCPServerList
	if err := f.e.svcs.StorageClient.List(t.Context(), &list); err != nil {
		t.Fatal("list shared component servers failed")
	}
	count := 0
	for _, server := range list.Items {
		if server.Spec.VMCPID != f.vmcp.ID {
			continue
		}
		count++
		if server.Spec.VMCPInstanceID != "" || server.Spec.IsSingleUser() || server.Spec.VMCPComponentID != f.vmcp.Components[0].ID {
			t.Fatal("component is dedicated or incorrectly scoped")
		}
		data, err := json.Marshal(server.Spec)
		if err != nil {
			t.Fatal("encode server specification")
		}
		for _, marker := range []string{f.a.key, f.b.key, f.rotated} {
			if strings.Contains(string(data), marker) {
				t.Fatal("user credential found in shared server specification")
			}
		}
	}
	if count != 1 {
		t.Fatalf("shared component count=%d; expected one", count)
	}
}
