//go:build e2e

package cg14

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/obot-platform/obot/pkg/api/router"
	"github.com/obot-platform/obot/pkg/controller"
	"github.com/obot-platform/obot/pkg/services"
	"github.com/obot-platform/obot/tests/e2e/harness"
	"gorm.io/gorm"
)

type environment struct {
	url               string
	svcs              *services.Services
	admin             *harness.Client
	mux               *router.Router
	server            *http.Server
	done              chan error
	controllerStarted bool
	cancel            context.CancelFunc
	servicesCancel    context.CancelFunc
}

// isolatedCase runs precisely this test/subtest in the existing compiled test
// binary. Child process exit contains the nil-election router's workers; its
// unsupported Stopped signal is not misrepresented as graceful drain evidence.
func isolatedCase(t *testing.T) bool {
	t.Helper()
	if os.Getenv("OBOT_CG14_EXECUTE") != "approved-local" {
		t.Fatal("BLOCKED: disposable local service execution approval required")
	}
	if os.Getenv("OBOT_CG14_CHILD") == t.Name() {
		result := os.Getenv("OBOT_CG14_RESULT")
		if result == "" {
			t.Fatal("child completion path missing")
		}
		// Registered before fixture cleanups, so this runs last and cannot mark a
		// test successful if assertions or explicit cleanup checks have failed.
		t.Cleanup(func() {
			if !t.Failed() {
				if err := os.WriteFile(result, []byte("complete\n"), 0o600); err != nil {
					t.Error("write child completion marker failed")
				}
			}
		})
		return true
	}
	if os.Getenv("OBOT_CG14_CHILD") != "" {
		t.Fatal("unexpected child test selection")
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal("locate compiled test binary failed")
	}
	result := filepath.Join(t.TempDir(), "completion")
	parts := strings.Split(t.Name(), "/")
	for i := range parts {
		parts[i] = "^" + regexp.QuoteMeta(parts[i]) + "$"
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-test.v", "-test.count=1", "-test.timeout=110s", "-test.run="+strings.Join(parts, "/"))
	cmd.Env = append(os.Environ(), "OBOT_CG14_CHILD="+t.Name(), "OBOT_CG14_RESULT="+result)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			t.Fatal("isolated child timed out; no containment pass")
		}
		t.Fatalf("isolated child failed: %v", err)
	}
	marker, err := os.ReadFile(result)
	if err != nil || string(marker) != "complete\n" {
		t.Fatal("child exited without verified test/cleanup completion")
	}
	t.Log("child assertions/explicit cleanup passed and process exited; nil-election worker graceful drain not established")
	return false
}

// No TestMain: selecting receiver unit tests must not start Obot or listeners.
func startEnvironment(t *testing.T) *environment {
	t.Helper()
	if os.Getenv("OBOT_CG14_EXECUTE") != "approved-local" {
		t.Fatal("BLOCKED: explicit disposable local service execution approval required; see README")
	}
	if os.Getenv("OBOT_CG14_CHILD") != t.Name() {
		t.Fatal("Obot lifecycle fixture requires the approved isolated subprocess boundary")
	}
	for _, key := range []string{"OPENAI_API_KEY", "ANTHROPIC_API_KEY", "OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "OTEL_EXPORTER_OTLP_LOGS_ENDPOINT"} {
		t.Setenv(key, "")
	}
	for _, key := range []string{"OTEL_TRACES_EXPORTER", "OTEL_METRICS_EXPORTER", "OTEL_LOGS_EXPORTER"} {
		t.Setenv(key, "none")
	}
	dir := t.TempDir()
	// The storage server writes relative serving-certificate files. Keep them
	// in disposable test storage; t.Chdir restores the original directory.
	t.Chdir(dir)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal("allocate loopback listener")
	}
	t.Cleanup(func() {
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Error("close listener")
		}
	})
	e := &environment{url: "http://" + listener.Addr().String()}
	ctx, cancel := context.WithCancel(context.Background())
	e.cancel = cancel
	servicesCtx, servicesCancel := context.WithCancel(context.Background())
	e.servicesCancel = servicesCancel
	t.Cleanup(func() { e.close(t) })
	config := environmentConfig(dir, listener.Addr().(*net.TCPAddr).Port, e.url)
	// Keep storage and service workers alive while the controller relinquishes
	// its lease and drains, as pkg/server.Run does in production.
	e.svcs, err = services.New(servicesCtx, config)
	if err != nil {
		t.Fatal("Obot services startup failed; capture sanitized operator diagnostics")
	}
	mux, err := router.NewRouter(ctx, e.svcs)
	if err != nil {
		t.Fatal("Obot router startup failed")
	}
	e.mux = mux
	ctrl, err := controller.New(e.svcs)
	if err != nil {
		t.Fatal("Obot controller construction failed")
	}
	if err := ctrl.PreStart(ctx); err != nil {
		t.Fatal("Obot controller pre-start failed")
	}
	if err := ctrl.Start(ctx); err != nil {
		t.Fatal("Obot controller start failed")
	}
	e.controllerStarted = true
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	e.server, e.done = server, done
	go func() { done <- server.Serve(listener) }()
	if err := harness.ActivateOwner(ctx, e.url, config.LocalAuthInitialOwnerSetupToken, harness.AdminPassword); err != nil {
		t.Fatal("activate synthetic owner failed")
	}
	e.admin, err = harness.Login(ctx, e.url, harness.AdminEmail, harness.AdminPassword)
	if err != nil {
		t.Fatal("synthetic owner login failed")
	}
	waitUntil(t, "default catalog", func() bool {
		resp, err := e.admin.Request(t.Context(), http.MethodGet, "/api/mcp-catalogs/default", nil, nil)
		return err == nil && resp.Status == http.StatusOK
	})
	return e
}

func (e *environment) close(t *testing.T) {
	t.Helper()
	e.cancel()
	defer e.servicesCancel()
	shutdown, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()
	if e.server != nil {
		if err := e.server.Shutdown(shutdown); err != nil {
			t.Error("HTTP shutdown failed")
		}
		select {
		case err := <-e.done:
			if !errors.Is(err, http.ErrServerClosed) {
				t.Error("HTTP serving failed")
			}
		case <-shutdown.Done():
			t.Error("HTTP shutdown timed out")
		}
	}
	if e.svcs == nil {
		return
	}
	if e.controllerStarted {
		select {
		case <-e.svcs.Router.Stopped():
		case <-shutdown.Done():
			t.Error("controller shutdown timed out: router_index=0")
		}
	}
	// The pinned nil-election runner never closes EveryReplicaRouter.Stopped.
	// Keep its services context alive through audit cleanup: storage teardown closes
	// the shared SQL pool. Deferred cancellation remains mandatory; isolatedCase
	// verifies child termination, not graceful every-replica worker drain.
	// Do not give subsequent cleanup an already-expired controller deadline.
	cleanup, cleanupCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cleanupCancel()
	if e.mux != nil {
		if err := e.mux.Close(); err != nil {
			t.Error("MCP router shutdown failed")
		}
	}
	e.svcs.MCPSessionManager.Close()
	if err := e.svcs.BifrostEngine.Shutdown(cleanup); err != nil {
		t.Error("LLM engine shutdown failed")
	}
	if err := e.svcs.GatewayClient.Close(); err != nil {
		t.Errorf("gateway shutdown failed: categories=%v", gatewayCloseCategories(err))
	}
	if err := e.svcs.AuditLogger.Close(); err != nil {
		t.Error("audit shutdown failed")
	}
	e.svcs.ProviderDispatcher.Close()
	if err := e.svcs.Otel.Shutdown(cleanup); err != nil {
		t.Error("telemetry shutdown failed")
	}
}

// Only fixed categories leave the error chain; never log driver messages or data.
func gatewayCloseCategories(err error) []string {
	categories := []string{}
	for _, sentinel := range []struct {
		err      error
		category string
	}{
		{sql.ErrConnDone, "sql-connection-closed"},
		{sql.ErrTxDone, "sql-transaction-done"},
		{gorm.ErrRecordNotFound, "record-not-found"},
		{gorm.ErrDuplicatedKey, "duplicate-key"},
		{gorm.ErrForeignKeyViolated, "foreign-key"},
	} {
		if errors.Is(err, sentinel.err) {
			categories = append(categories, sentinel.category)
		}
	}
	var coded interface{ Code() int }
	if errors.As(err, &coded) {
		categories = append(categories, fmt.Sprintf("driver-code-%d", coded.Code()))
	}
	if errors.Is(err, context.Canceled) {
		categories = append(categories, "context-canceled")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		categories = append(categories, "deadline-exceeded")
	}
	stages := []struct{ prefix, category string }{
		{"failed to persist egress audit logs: ", "egress-audit"},
		{"failed to persist audit logs: ", "mcp-audit"},
		{"failed to persist enforcement decisions: ", "enforcement-audit"},
		{"failed to persist LLM audit logs: ", "llm-audit"},
		{"invalid audit log source fields: ", "source-validation"},
		{"failed to insert audit logs: ", "audit-insert"},
		{"failed to insert orphaned response audit log: ", "orphan-response-insert"},
		{"failed to query for existing audit log: ", "audit-lookup"},
		{"failed to update audit log with response data: ", "audit-update"},
	}
	var visit func(error, int)
	visit = func(current error, depth int) {
		if current == nil || depth >= 32 {
			return
		}
		for _, leaf := range []struct{ message, category string }{
			{"sql: database is closed", "sql-database-closed"},
			{"database is locked", "database-locked"},
			{"database table is locked", "database-table-locked"},
			{"driver: bad connection", "driver-bad-connection"},
		} {
			if current.Error() == leaf.message {
				categories = append(categories, leaf.category)
			}
		}
		for _, stage := range stages {
			if strings.HasPrefix(current.Error(), stage.prefix) {
				found := false
				for _, category := range categories {
					found = found || category == stage.category
				}
				if !found {
					categories = append(categories, stage.category)
				}
			}
		}
		if joined, ok := current.(interface{ Unwrap() []error }); ok {
			for _, child := range joined.Unwrap() {
				visit(child, depth+1)
			}
		} else {
			visit(errors.Unwrap(current), depth+1)
		}
	}
	visit(err, 0)
	if len(categories) == 0 {
		categories = append(categories, "unclassified")
	}
	return categories
}

func TestCG14GatewayCloseCategories(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{name: "canceled", err: fmt.Errorf("failed to persist audit logs: %w", context.Canceled), want: "context-canceled,mcp-audit"},
		{name: "joined", err: errors.Join(context.DeadlineExceeded, fmt.Errorf("failed to persist egress audit logs: %w", errors.New("synthetic-private-data"))), want: "deadline-exceeded,egress-audit"},
		{name: "unknown", err: errors.New("synthetic-private-data"), want: "unclassified"},
		{name: "database", err: fmt.Errorf("failed to insert audit logs: %w", sql.ErrConnDone), want: "sql-connection-closed,audit-insert"},
		{name: "closed database", err: fmt.Errorf("failed to persist audit logs: %w", errors.New("sql: database is closed")), want: "mcp-audit,sql-database-closed"},
		{name: "update", err: fmt.Errorf("failed to update audit log with response data: %w", errors.New("database is locked")), want: "audit-update,database-locked"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := strings.Join(gatewayCloseCategories(tc.err), ","); got != tc.want {
				t.Fatalf("categories=%q want=%q", got, tc.want)
			}
		})
	}
}

func environmentConfig(dir string, port int, url string) services.Config {
	c := services.Config{
		GitMaxRepoSizeMB:                               100,
		HTTPListenPort:                                 port,
		EnableAuthentication:                           true,
		LocalAuthInitialOwnerEmail:                     harness.AdminEmail,
		LocalAuthInitialOwnerSetupToken:                "cg14-setup-" + harness.RandomSuffix() + harness.RandomSuffix() + harness.RandomSuffix() + harness.RandomSuffix(),
		LocalAuthInitialOwnerSetupTokenExpirationHours: 1,
		ElectionFile:                                   filepath.Join(dir, "election"),
		MCPOAuthClientExpiration:                       "30d",
		ProductAnalyticsMode:                           "off",
		DisableUpdateCheck:                             true,
		LLMGatewayDataDir:                              filepath.Join(dir, "model-data"),
		LLMGatewayModelDataURL:                         "off",
		LLMGatewayLogLevel:                             "warn",
	}
	c.Hostname, c.UIHostname = url, url
	c.DSN = "sqlite://file:" + filepath.Join(dir, "obot.db") + "?_journal=WAL&_busy_timeout=30000"
	c.AuditLogsMode = "off" // Matches the existing local harness; not audit acceptance evidence.
	c.DailyUserInputTokenLimit, c.DailyUserOutputTokenLimit = -1, -1
	c.UnauthenticatedRateLimit, c.AuthenticatedRateLimit = 1000, 1000
	c.MCPRuntimeBackend = "cloudfoundry" // Gateway-served remote/vMCP runtimes; no CF API calls.
	c.DisallowLocalhostMCP = false       // Disposable loopback-only synthetic receiver.
	c.DisallowPrivateIPMCP, c.DisallowLinkLocalMCP = true, true
	c.MCPSecretBindingAllowedLabel = "obot.obot.ai/allow-secret-binding"
	c.SingleUserIdleServerShutdownHours, c.MultiUserIdleServerShutdownHours = -1, -1
	c.MCPAuditLogPersistIntervalSeconds, c.MCPAuditLogsPersistBatchSize = 1, 100
	return c
}

func waitUntil(t *testing.T, label string, check func() bool) {
	t.Helper()
	deadline := time.NewTimer(30 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		if check() {
			return
		}
		select {
		case <-deadline.C:
			t.Fatalf("timed out waiting for %s", label)
		case <-t.Context().Done():
			t.Fatal("test canceled")
		case <-tick.C:
		}
	}
}
