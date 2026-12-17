---
title: "CG-14 synthetic credential lifecycle preparation"
description: "Dedicated real Obot routing tests, acceptance matrix and execution gates"
status: draft
tier: 2
last_updated: "2026-12-17"
related_files: ["VERIFICATION.md", "TRACKED-WORK.md"]
---

# CG-14 credential lifecycle preparation

AI-assisted draft; human review required. This is not CG-14 completion, security
acceptance, personal-key rollout authorization or SAM.gov verification.

## Current pickup status — 2026-12-17

**Supersedes older runtime/blocker summaries below:** branch refreshed to reviewed
main `0e467b8f2`, including provider digest40915063. With user-approved sandbox
exception in CLAUDE.md, verified GitHub Go1.27.5 and scratch-backed offline caches,
receiver/isolation, complete ordinary and race CG14 suites, nine affected packages,
vet, dependency-security check, Go build/metadata and module integrity all PASS.
Full ordinary/race packages55.309s/203.449s; no race or shutdown-failed messages.
No assertions changed. See VERIFICATION.md for provenance, limits and exact evidence.

Current security update: operator-transferred official schema-v2 Trivy DB passed
transfer checksums and freshness review in `/scratch/shared/trivy-cache`. Offline
rebuilt CG14 binary scan PASS exit0, obot gobinary383 packages, stdlib v1.27.5,
zero vulnerabilities, no ignores/severity filters. Old six Go1.27.4 findings are
superseded for this exact binary. Next: complete final-tree lint/secrets and human
review. Final configured lint PASS: all ten targets exit0/0 issues with approved
GOGC20/GOMEMLIMIT800MiB serial retry, all linters/timeouts retained. Initial download
failure and confirmed OOM remain historical evidence. Exact-submission Gitleaks
PASS; documentation updates require a separately retained refreshed rescan.
Main's published image scan has zero vulnerabilities and Go1.27.5 in
both binaries, but is not evidence for CG14's uncommitted dependency replacements.
Restart/replica/FastMCP/final-image/live gates remain open; no CG14 completion.

The scoped sandbox exception supersedes operator-local-only statements below for
its explicitly listed stages only. Downloads are a separate approved setup stage;
tests/builds remain offline, readonly, GOMAXPROCS2/-p1, with scratch evidence and
resource preflight. The documented original race command and its history remain
retained; the new successful sandbox run is explicitly labeled constrained -p1.

## Approved subprocess cleanup amendment (2026-12-16)

Each lifecycle test/removal subtest runs in a dedicated subprocess of the already
compiled test binary. No extra build, package, external service or dependency is
introduced. The parent selects the exact test, enforces a two-minute timeout and
requires both exit0 and a completion marker written only after assertions and
explicit cleanup have passed. The child retains HTTP/session/leader-controller/
gateway/telemetry cleanup checks. Failed assertions, cleanup errors, child crashes,
missing markers and timeouts fail the parent; they are not converted into passes.

Pinned nah nil-election routers do not close Stopped. That unsupported assertion
is replaced, with operator approval, by actual child termination. This establishes
process resource containment, **not graceful every-replica worker drain**. Parent
temp storage is removed only after the child exits. Receiver unit tests still run
without processes/listeners. Child output is the normal test output, with no new
credential logging. Full-suite/race/build verification remains operator-local.

First revalidate receiver tests and the single isolation case using the commands
below. The uppercase configuration-key correction and subprocess amendment are
not yet runtime verified. Original failed runs remain in VERIFICATION.md.

Latest operator run: receiver tests exit0; isolated lifecycle child exits1 promptly
at administrator-canary connection-create403 (no timeout). The fixture now grants
the exact synthetic owner its own profile rather than assuming management rights
grant consumption. A/B profiles and wrong-owner assertions are unchanged. Rerun
focused isolation; no lifecycle PASS or graceful worker drain claimed.

## Baseline and scope

Branch `test/cg14-shared-credential-lifecycle` starts at
`48f6fa27c8f37d8420245de423d85544a2219fbf` (locally cached main, PR #62 merge).
Worktree: `/Users/marksaronson/Documents/code_projects/mcp-server-hub/obot-cg14-shared-credential-lifecycle`.
It includes CG-11/CG-13 source hardening, CG-19 challenge handling, CG-12 scoped
TLS support and committed CG-28/immutable mmmcp integration. Existing dirty CG-28
checkout changes were not copied. Only the eight files in this directory change.

Tests compose real services, storage, router, controllers and MCP client sessions.
Two actual local-auth non-administrator users configure separate vMCP connections
to one shared remote component through supported APIs. Only Obot authentication
is attached to the client; upstream credentials are resolved by Obot, not injected
by the test client. An administrator connection provides an isolated fallback canary.
Shared server specs are inspected without printing their contents.

The synthetic receiver implements stateless JSON MCP initialize/list/call/ping.
Only counts, booleans and opaque identities/generation labels leave its private
credential lookup. Tool arguments contain an opaque call ID, never a credential.
The concurrency barrier requires actual overlapping upstream tool calls. There
is no TestMain, so receiver unit-test selection starts no listeners.

Disposable SQLite follows the existing local harness's unencrypted-storage mode;
only generated synthetic data is used. This does not prove encrypted credential
custody, production key management or CG-5 acceptance. Startup and shutdown must
be verified before interpreting lifecycle observations as acceptance evidence.

## Acceptance matrix

**Blocking race gate:** race suite FAIL, explicit exit1, package149.942s. Reports
identify composite WebSocket deadline/write races and controller shared-object
update/matcher races, plus explicit gateway cleanup failures. Implementation halted
pending owner/security review and separately approved triage/remediation. Non-race
suite PASS is retained, not converted into overall acceptance. No check disabled,
assertion weakened, dependency patched or production code changed. See PREP-25/26/27
and actual verification transcript; preserve operator race logs privately.

**Current result (supersedes earlier failure summaries below):** corrected prepared
CG14 suite PASS, explicit exit0, package15.743s. Concurrent configuration child1.68s/
parent1.76s, snapshot-clearing regression and receiver tests visibly PASS. The full
selected suite command passed; individual rotation/removal/CG19 timing lines for
this latest run were not supplied. Retain complete operator-local log for review.
Earlier failure history and rotation measurements are not erased. No Go source
changes followed this PASS; documentation-only verification-status updates follow.

**Complete evidence update:** the full run also passed rotation (13ms reconciliation,
104ms first new generation, one attempt) and access revocation. Deconfigure/empty,
CG19 and concurrent-reset failed while waiting on status; fixture fresh-snapshot
decoding now fixes retained omitted Configured=true and has a regression test.
Deletion now requires storageNotFound plus separate API denial. All corrections
need rerun; no production/stale-key forwarding gap proved by those waits.

**Latest full-suite result:** FAIL, exit1, package166.842s. Concurrent configuration
child/parent failed; actual assertion diagnostic and other lifecycle results were
not supplied. Receiver tests passed. Concurrent configuration is **failing, cause
pending evidence**; omitted rotation/removal/CG19 results remain unknown. The prior
focused isolation PASS below remains separate, not full-suite acceptance.

Operator-local receiver tests passed (exit0), and the corrected focused isolation
case now passes (exit0): child1.92s, parent2.01s, package4.650s. Parent verified
completion and child exit after assertions/explicit cleanup. Earlier failed runs
remain in VERIFICATION.md. Remaining lifecycle cases need corrected-tree reruns.

| Case | Prepared test / limitation | Current status |
|---|---|---|
| Two users, one shared component | `TestCG14SharedCredentialIsolation` | Local PASS, exit0 |
| Concurrent calls | Four paired barrier rounds in isolation test | Local PASS |
| Wrong-owner read/configure/delete/connect | Denial and unchanged upstream counters | Local PASS |
| Rotation, retained connection/session | `TestCG14RotationRetainedSession`; fresh-session control | Local suite PASS |
| Deconfigure/empty required value/delete/revoke | `TestCG14CredentialRemovalLifecycle` | Local suite PASS |
| No administrator fallback | Separate admin connection canary; no post-removal forwarding | Local suite PASS |
| No user values in shared server spec | Checked at setup and after lifecycle operations | Focused local PASS; remaining lifecycle pending |
| Concurrent configuration | `TestCG14ConcurrentConfiguration`; deterministic final write | Local suite PASS |
| CG-19 response contract | Separate `TestCG14CG19MissingConfigurationChallenge` | Local suite PASS |
| Stateless upstream | Synthetic JSON receiver through vMCP | Focused local PASS |
| Gateway restart | Existing process harness supports restart; this environment does not yet reconstruct safely | Tracked/blocked |
| Multiple gateways | Existing E2E process harness available; pinned disposable shared DB needed | Tracked/blocked |
| Multiple services/failover | No real routing/load-balancer topology here | Tracked/blocked |
| Legacy/FastMCP 4/session compatibility | Receiver is stateless, not a FastMCP emulator | Tracked/blocked |
| Audit/detail/export/log redaction | This local harness does not establish those acceptance surfaces | CG-11/CG-13 gates |
| Integrated image/live lifecycle | No image selected or deployed by this track | CG-12/CG-11/CG-13 gates |

Prepared lifecycle rows pass in the corrected local suite; race, affected packages,
lint/build/security and independent review are still pending. Restart/replica/
FastMCP/live rows retain existing blockers. No graceful nil-election worker drain
is established. Earlier execution notes below are historical, not current status.

Rotation reports measured reconciliation and first-new-generation elapsed time,
allowing old-generation observations during propagation. It never promises instant
revocation. Removal checks are after the documented reconciliation/deletion/access
boundary, with no in-flight user calls; they assert no additional upstream requests.
If existing sessions remain stale, report the production gap rather than reconnecting
to manufacture a pass. Concurrent writes do not assert an unsupported winner order.

## Execution gates and commands

### Approved immutable integration (2026-12-16)

AI-assisted scoped integration now uses nah merge
`f27b0757d54d3118abf36ce3e5fcdc7cd249119a` and remotedialer implementation
`c60070503e9665e85352ee4b61210b6d047023fd`, with checksum-verified fork replacements
in root go.mod. Original import/module identities remain unchanged. Remotedialer
PR1 merged in mark-aronson's fork, not an assumed GSA fork. Its broader merge
`041555349e61c2b815807fc6448e709f25cc1f4f` includes unselected upstream changes and
requires Go1.27.5. User explicitly approved the narrower implementation revision.
See VERIFICATION for exact pseudo-versions, checksums and actual module checks.

Full/race/build checks remain **operator-local**. Use an already installed
Go >=1.27.4; no automatic toolchain/scanner installation. Scratch Go1.27.4 exists
in this sandbox, but does not override its execution restrictions. On the execution
host, use `/scratch` only if provisioned there; do not assume sandbox caches exist
on macOS. Populate the exact pinned graph with checksum verification before offline
checks, then use this environment and capture helper (bash):

```bash
export GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2
export GOMODCACHE=/scratch/go-mod GOCACHE=/scratch/cg14-build-cache GOTMPDIR=/scratch/cg14-build-tmp
mkdir -p "$GOCACHE" "$GOTMPDIR" /scratch/cg14-integration/operator-evidence
GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org go mod download
GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org go list -m -json all
export GOPROXY=off GOSUMDB=sum.golang.org
capture() {
  local name="$1" rc
  shift
  date -u +%FT%TZ
  printf 'command:'; printf ' %q' "$@"; printf '\n'
  "$@" > "/scratch/cg14-integration/operator-evidence/$name.log" 2>&1
  rc=$?
  cat "/scratch/cg14-integration/operator-evidence/$name.log"
  printf '%s_exit=%s\n' "$name" "$rc" | tee "/scratch/cg14-integration/operator-evidence/$name.exit"
  return "$rc"
}
capture resolved go list -m -json github.com/obot-platform/nah github.com/rancher/remotedialer
capture integrity go mod verify
capture cg14_race env OBOT_CG14_EXECUTE=approved-local go test -race -count=1 -v -tags=e2e -timeout=15m ./tests/e2e/cg14
```

The race command above is the original **documented** command, selecting all five
lifecycle tests/four removal subtests and receiver regressions. Supplied evidence
does not retain its original raw shell invocation. Do not omit cases. Preserve all
race/cleanup/assertion output. Any additional `-p=1` constrained run is separately
labeled, not substituted for the original. No GORACE suppression or timeout increase.
Stop on failure, retain evidence and request amended approval before diagnostics,
fixture/production repairs or other scope expansion. PREP27 cleanup is unchanged.

After a passing race gate, capture ordinary CG14 (`-p=1 -count=1 -v -tags=e2e
-timeout=10m -run '^TestCG14'`), affected packages from below plus
`./pkg/gateway/client`, `go vet -p=1 ./...`, and ordinary main/submodule tests.
Run the existing build security-dependency check and build operator-local with
`GOFLAGS='-mod=readonly -p=1' make build`. In immutable dependency source checkouts,
run the previously recorded nah focused/router-count10/full ordinary/full race/
vet/build commands and remotedialer TestWSConn-count20/full ordinary/full race/
vet/build commands; do not execute or modify module-cache source. Capture every exit.
Installed approved lint/security checks remain required; missing tools/databases
are BLOCKED. Docker/NPX integration, replicas/FastMCP/live gates are not authorized
by this integration. Check scratch storage between stages; never discard old caches
to force a pass. No CG14 completion inferred from dependency integration.

Run operator-local only after explicit approval for loopback listeners, disposable
SQLite writes, synthetic local-account creation and test-owned cleanup. The approval
sentinel is deliberate; without it lifecycle tests fail BLOCKED rather than skip.
No external requests, dependency installs, image pulls, CF calls or npm execution
are needed or authorized. Review startup before use; defaults for provider registries,
catalog/skill/MDM sources remain empty, updates/model refresh/product telemetry are
off. OTel exporters are disabled test-locally. No production settings change.

**2026-12-16 gate update:** operator approved local service execution and test-owned
cleanup. Sandbox focused verification stopped before compilation because installed
Go1.27.3 is below required Go1.27.4. Use an already installed Go >=1.27.4 operator-
local; do not enable automatic toolchain/dependency downloads. Full transcript is
in `VERIFICATION.md`. Runtime acceptance remains unverified.

**Operator rerun:** supplied Go1.27.5 receiver results passed, lifecycle setup failed.
The fixture now reuses the existing owner's synthetic email domain (no allowlist
widening) and keeps services alive through controller drain. Rerun receiver tests,
then the lifecycle command with `-run '^TestCG14SharedCredentialIsolation$'` and
capture its exit status before attempting the full lifecycle suite.

**Second focused rerun:** user creation now succeeds; setup fails later with POST400
and cleanup identifies the every-replica router. Catalog declarations now omit the
unsupported UserAllowed flag while retaining the vMCP userAllowed policy. Shutdown
cancels the services-owned router before waiting for it. Both corrections remain
pending focused runtime revalidation; do not interpret either run as lifecycle PASS.

**Third focused run:** catalog creation succeeds, vMCP-create returns400, and
every-replica cleanup still times out. No lifecycle assertion reached. Diagnostics
now report allowlisted validation categories/byte count only, not response bodies.
Further source fixes wait for that evidence and pinned nah shutdown-semantics review.

**Fourth focused run:** validation categories identify the required header/policy
key mismatch. Catalog headers are normalized uppercase; fixture keys now match,
with a returned-declaration assertion. Cleanup still fails. Inspect pinned nah
shutdown implementation before another run; no lifecycle PASS established.

```bash
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly
go test -count=1 -v -tags=e2e -timeout=3m ./tests/e2e/cg14 -run '^TestCG14Receiver'
```

After service/cleanup approval, set `OBOT_CG14_EXECUTE=approved-local` only for the
following commands:

```bash
OBOT_CG14_EXECUTE=approved-local go test -count=1 -v -tags=e2e -timeout=10m ./tests/e2e/cg14 -run '^TestCG14'
OBOT_CG14_EXECUTE=approved-local go test -race -count=1 -v -tags=e2e -timeout=15m ./tests/e2e/cg14
go test -count=1 ./pkg/vmcp/... ./pkg/api/authz ./pkg/api/handlers ./pkg/api/handlers/mcpgateway/... ./pkg/mcp ./pkg/safehttp ./pkg/tunnel
make test
make build
```

Static/security commands (installed approved tools only):

```bash
gofmt -l tests/e2e/cg14
git diff --check
golangci-lint run --build-tags=e2e ./tests/e2e/cg14/...
gitleaks dir --redact=100 tests/e2e/cg14
```

Run repository `make lint-go` only with installed pinned v2.14.0 tooling to avoid
its automatic installation. Govulncheck/SCA require an approved local database or
separate database-network approval. `make test-integration` starts the existing
Docker/NPX suite and needs separate execution/download approval. Do not use
`make validate-go-code` here: it tidies/generates and requires a clean committed tree.
Capture UTC time, exact command, tested SHA, outputs and exit status immediately.
Go/module setup errors are BLOCKED; do not silently enable downloads.

## Handoff and rollback

Final integrated verification must use the reviewed CG-28 changes and their own
response assertions, not this suite as a substitute. Live credential testing still
needs CG-12 approval, CG-11/CG-13 acceptance and a reviewed immutable deployed image.
CG-15 owns SAM.gov adoption. Tracker coordination goes through the hub owner;
do not edit its dirty `cloudgov/TRACKED-WORK.md` from this worktree.

Rollback is removal of this track's approved new files/worktree after explicit
approval, preserving evidence and existing checkouts. No production code, module,
authentication, deployment or CI change needs reverting.
