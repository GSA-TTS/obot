package client_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/maximhq/bifrost/core/schemas"
	tables "github.com/maximhq/bifrost/framework/configstore/tables"
	"github.com/obot-platform/obot/pkg/llmcore/client"
	"github.com/obot-platform/obot/pkg/storage"
	v1 "github.com/obot-platform/obot/pkg/storage/apis/obot.obot.ai/v1"
	sservices "github.com/obot-platform/obot/pkg/storage/services"
	"github.com/obot-platform/obot/pkg/system"
	"github.com/stretchr/testify/require"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
)

// Run first with ordinary old-pinned go.mod, then with cg28-upgrade.mod.
// Hand-authored synthetic fixtures become baseline-validated evidence only after
// the old-pinned run passes. Plaintext codec is storage-test-only.
func cg28ReadFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "cg28-upgrade", name+".json"))
	require.NoError(t, err)
	return string(data)
}

// Legacy string inputs and canonical persisted objects must resolve identically.
// Keep this targeted: unrelated JSON strings/objects are not interchangeable.
func TestCG28LegacySecretStringUpgrade(t *testing.T) {
	const value = "synthetic\"credential\\path"
	encoded, err := json.Marshal(value)
	require.NoError(t, err)
	var legacy schemas.SecretVar
	require.NoError(t, json.Unmarshal(encoded, &legacy))
	require.Equal(t, value, legacy.GetValue())
	require.Equal(t, schemas.SecretTypePlainText, legacy.Type())
	canonical, err := json.Marshal(legacy)
	require.NoError(t, err)
	var restored schemas.SecretVar
	require.NoError(t, json.Unmarshal(canonical, &restored))
	require.Equal(t, value, restored.GetValue())
	require.Equal(t, schemas.SecretTypePlainText, restored.Type())
}

// Require every old fixture field, including false/zero/null values, to survive.
// Candidate-added defaults may exist, but cannot hide dropped old fields.
func cg28RequireFields(t *testing.T, expected, actual any, path string) {
	t.Helper()
	switch want := expected.(type) {
	case map[string]any:
		got, ok := actual.(map[string]any)
		require.True(t, ok, path)
		for key, value := range want {
			child, exists := got[key]
			require.True(t, exists, "missing field %s.%s", path, key)
			cg28RequireFields(t, value, child, path+"."+key)
		}
	case []any:
		got, ok := actual.([]any)
		require.True(t, ok, path)
		require.Len(t, got, len(want), path)
		for i := range want {
			cg28RequireFields(t, want[i], got[i], path)
		}
	default:
		require.Equal(t, expected, actual, path)
	}
}

func cg28RequirePayload(t *testing.T, expected, actual string) {
	t.Helper()
	var want, got any
	require.NoError(t, json.Unmarshal([]byte(expected), &want))
	require.NoError(t, json.Unmarshal([]byte(actual), &got))
	cg28RequireFields(t, want, got, "payload")
}

func cg28ResourceStore(t *testing.T) (context.Context, kclient.Client, *client.Client) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	dir := t.TempDir()
	api, _, db, _, err := storage.Start(ctx, sservices.Config{
		DSN:          "sqlite://file:" + filepath.Join(dir, "compat.db") + "?_journal=WAL&_busy_timeout=30000",
		StorageToken: "cg28-synthetic-only",
	})
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		require.NoError(t, db.SQLDB.Close())
	})
	return ctx, api, newStore(t, api)
}

func TestCG28StoredConfigurationUpgrade(t *testing.T) {
	ctx, api, store := cg28ResourceStore(t)
	provider := v1.LLMGatewayProvider{Name: "cg28-provider", Namespace: system.DefaultNamespace,
		Spec: v1.LLMGatewayResourceSpec{ID: "azure", Payload: cg28ReadFixture(t, "provider")}}
	rule := v1.LLMGatewayRoutingRule{Name: "cg28-rule-row", Namespace: system.DefaultNamespace,
		Spec: v1.LLMGatewayResourceSpec{ID: "cg28-rule", Payload: cg28ReadFixture(t, "rule")}}
	settings := v1.LLMGatewayConfig{Name: system.LLMGatewayConfigName, Namespace: system.DefaultNamespace,
		Spec: v1.LLMGatewayResourceSpec{ID: system.LLMGatewayConfigName, Payload: cg28ReadFixture(t, "settings")}}
	for _, obj := range []kclient.Object{&provider, &rule, &settings} {
		require.NoError(t, api.Create(ctx, obj))
	}
	before, err := store.Load(ctx)
	require.NoError(t, err)
	require.Empty(t, before.ProviderErrors)
	pc := before.Config.Providers[schemas.ModelProvider("azure")]
	require.Equal(t, 30, pc.NetworkConfig.DefaultRequestTimeoutInSeconds)
	require.Equal(t, 2, pc.NetworkConfig.MaxRetries)
	require.False(t, pc.NetworkConfig.AllowPrivateNetwork)
	require.Equal(t, "synthetic\"credential\\path", before.Config.Keys["azure"][0].Value.GetValue())
	r := before.Config.Rules["cg28-rule"]
	require.True(t, r.EnabledValue())
	require.Equal(t, "global", r.Scope)
	require.Equal(t, "cg28-rule", r.Targets[0].RuleID)
	var proxy tables.GlobalProxyConfig
	require.NoError(t, json.Unmarshal(before.Config.Settings["proxy"], &proxy))
	require.False(t, proxy.Enabled)
	require.False(t, proxy.SkipTLSVerify)
	cg28EditAndCheck(ctx, t, api, store, &provider, &rule, &settings)
}

func cg28EditAndCheck(ctx context.Context, t *testing.T, api kclient.Client, store *client.Client,
	provider *v1.LLMGatewayProvider, rule *v1.LLMGatewayRoutingRule, settings *v1.LLMGatewayConfig) {
	t.Helper()
	// Public mutation methods use deterministic resource names. Create via those
	// methods first, then replace payloads with old fixture bytes for the roundtrip.
	require.NoError(t, api.Delete(ctx, provider))
	var aggregate client.Provider
	require.NoError(t, json.Unmarshal([]byte(provider.Spec.Payload), &aggregate))
	require.NoError(t, store.CreateProvider(ctx, "azure", aggregate))
	var providers v1.LLMGatewayProviderList
	require.NoError(t, api.List(ctx, &providers))
	require.Len(t, providers.Items, 1)
	*provider = providers.Items[0]
	provider.Spec.Payload = cg28ReadFixture(t, "provider")
	require.NoError(t, api.Update(ctx, provider))
	require.NoError(t, api.Delete(ctx, rule))
	var typedRule tables.TableRoutingRule
	require.NoError(t, json.Unmarshal([]byte(rule.Spec.Payload), &typedRule))
	require.NoError(t, store.PutRule(ctx, typedRule))
	var rules v1.LLMGatewayRoutingRuleList
	require.NoError(t, api.List(ctx, &rules))
	require.Len(t, rules.Items, 1)
	*rule = rules.Items[0]
	rule.Spec.Payload = cg28ReadFixture(t, "rule")
	require.NoError(t, api.Update(ctx, rule))
	require.NoError(t, store.MutateProvider(ctx, "azure", func(p *client.Provider) error {
		p.Keys[0].Name = "edited-key"
		return nil
	}))
	require.NoError(t, store.MutateRule(ctx, "cg28-rule", func(r *tables.TableRoutingRule) error {
		r.Description = "edited description"
		return nil
	}))
	require.NoError(t, store.MutateSettings(ctx, func(s map[string]json.RawMessage) error {
		s["cg28-edit"] = json.RawMessage(`true`)
		return nil
	}))
	for _, obj := range []kclient.Object{provider, rule, settings} {
		require.NoError(t, api.Get(ctx, kclient.ObjectKeyFromObject(obj), obj))
	}
	var wantProvider map[string]any
	require.NoError(t, json.Unmarshal([]byte(cg28ReadFixture(t, "provider")), &wantProvider))
	wantProvider["Keys"].([]any)[0].(map[string]any)["name"] = "edited-key"
	want, err := json.Marshal(wantProvider)
	require.NoError(t, err)
	cg28RequirePayload(t, string(want), provider.Spec.Payload)
	var wantRule map[string]any
	require.NoError(t, json.Unmarshal([]byte(cg28ReadFixture(t, "rule")), &wantRule))
	wantRule["description"] = "edited description"
	want, err = json.Marshal(wantRule)
	require.NoError(t, err)
	cg28RequirePayload(t, string(want), rule.Spec.Payload)
	cg28RequirePayload(t, cg28ReadFixture(t, "settings"), settings.Spec.Payload)
	loaded, err := store.Load(ctx)
	require.NoError(t, err)
	require.Empty(t, loaded.ProviderErrors)
	require.False(t, loaded.Config.Providers[schemas.ModelProvider("azure")].NetworkConfig.AllowPrivateNetwork)
	require.Equal(t, "edited-key", loaded.Config.Keys["azure"][0].Name)
	require.Equal(t, "edited description", loaded.Config.Rules["cg28-rule"].Description)
	require.JSONEq(t, "true", string(loaded.Config.Settings["cg28-edit"]))
}
