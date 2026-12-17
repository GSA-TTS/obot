---
title: "CG-14 local preparation tracking"
description: "Durable scoped records for the hub tracker owner's coordination"
status: draft
tier: 2
last_updated: "2026-12-17"
related_files: ["README.md", "VERIFICATION.md"]
---

# Local CG-14 tracking — AI-assisted

Hub owner remains authoritative for CG-14 status. These records do not close,
duplicate ownership of or amend CG-19/CG-28. No competing hub tracker edit made.

| Record | Status / blocker | Pickup trigger / concrete action |
|---|---|---|
| PREP-1: first compilation and execution | Service/cleanup execution approved 2026-12-16; focused sandbox attempt blocked before compilation: installed Go1.27.3 below module Go1.27.4, exit 1 | Run README commands operator-local with installed Go >=1.27.4; retain actual output; fix only fixture defects within eight-file scope. Toolchain installation remains separately gated |
| PREP-2: gateway restart | Blocked: current composed services do not expose verified bounded all-router teardown/reconstruction | Approve exact harness extension after PREP-1; retain DB, connection identity, compare pre/post restart generations |
| PREP-3: multiple gateway replicas | Blocked: existing cluster starts floating postgres:17-alpine | Approve pinned disposable DB artifact/runtime and exact test harness scope; verify isolation on both gateways |
| PREP-4: service replicas/failover | Blocked: no service-routing topology in local fixture | Approve exact synthetic load-balancer/replica scope; prove calls land on each replica and preserve isolation |
| PREP-5: legacy/FastMCP compatibility | Blocked: no reviewed exact FastMCP 4 artifact/execution | Supply reviewed pinned artifact and authorize listener/runtime; run retained-session lifecycle through actual vMCP |
| PREP-6: integrated/live acceptance | Blocked: CG-12 approval, CG-11/CG-13 acceptance, reviewed image and execution authorization | Record exact source/image association; rerun CG14 plus separate CG19/CG28 response contracts in approved test environment |
| PREP-7: hub provenance/status handoff | Pending tracker owner | Record local PR62 merge baseline, scoped preparation and these remaining blockers without marking CG14 done |
| PREP-8: fixture maintainability review | Open: setup/config/dispatch functions exceed 50-line guideline | First human review before adoption; split helpers within approved eight files without changing assertions |
| PREP-9: setup POST400 | Reproduced in every lifecycle case; fixture domain differs from initial-owner allowlist. Scoped correction drafted | Rerun focused isolation case with owner-domain synthetic users; do not relax auth policy; record next exact safe endpoint/status if it fails |
| PREP-10: controller shutdown timeout | Reproduced after setup failures; fixture cancels storage/services before controller drain. Separate-lifetime correction drafted, not verified | Rerun focused isolation case and require cleanup to pass; preserve router-index timeout and request approval if production gap emerges |
| PREP-11: generated storage certificates | Operator execution produced apiserver.local.config/ in package working directory; preserved, not a submission file. Scoped t.Chdir correction drafted | Verify rerun confines new certificate artifacts to disposable temp directory; existing artifact disposal requires explicit operator approval |
| PREP-12: catalog declaration POST400 | Focused rerun created both users, then POST400; source rejects catalog UserAllowed flag. Test-only correction removes flag from catalog, retains vMCP policy | Rerun focused isolation; require real shared-user routing/isolation and no weakened assertions |
| PREP-13: every-replica shutdown ordering | Focused rerun timed out router_index=1; services cancellation occurred after waiting for services-owned router. Ordering correction drafted | Rerun focused isolation with both router timeout assertions enabled; capture actual cleanup outcome |
| PREP-14: unresolved vMCP-create400 | Third focused run reaches catalog creation then vMCP POST400; allowlisted error-category diagnostics drafted | Capture fixed diagnostic categories before changing fixture; request amended approval if a production gap is evidenced |
| PREP-15: persistent every-replica timeout | Third focused run still times out index1 after cancellation reorder; no cause established | Inspect installed pinned nah Router.Start/Stopped semantics operator-local; preserve timeout assertion and bounded cleanup; no production patch without approval |
| PREP-16: normalized policy-key mismatch | Fourth focused run validation identifies required configuration prohibited; source uppercases catalog header keys while vMCP policy compares exactly. Uppercase fixture key and declaration-match assertion drafted | Rerun focused isolation after pinned nah cleanup-semantics inspection; no relaxed required-field assertion or production change |
| PREP-17: nil-election completion semantics | Pinned Router.Start/Stopped/done excerpts supplied; no proof nil ElectionConfig.Run invokes done or drains backend | Inspect pinned leader ElectionConfig.Run nil branch and Router.startHandlers operator-local; if production gap established, preserve evidence and request amended plan rather than altering dependency |
| PREP-18: unsupported nil-election cleanup signal | Confirmed pinned nil ElectionConfig.Run never calls signalDone although startHandlers creates signalStopped; repeated index1 timeouts explained, worker drain still unproven | Obtain amended test-only cleanup plan approval, inspect supported public API; establish bounded observable completion without removing checks or editing nah/module/production code. Coordinate dependency finding with hub owner, not CG28 remediation |
| PREP-19: approved subprocess containment | Operator-approved amendment implemented in test files; exact child selection, timeout, exit/marker checks; unverified | Rerun receiver and focused isolation operator-local; require actual exit0 and completion marker. Record containment separately from graceful-worker-drain acceptance |
| PREP-20: declaration assertion compile error | Both operator commands exit1 before execution: entry.Config undefined; corrected to entry.Manifest.Config per source type | Recompile receiver selection first, then focused isolation; retain declaration-match assertion and record actual exits |
| PREP-21: administrator canary connection denied | Isolated child reaches connection-create403; fixture did not grant canary owner vMCP consumption profile. Exact-owner separate profile drafted | Rerun focused isolation; preserve A/B isolation/revocation profiles and no wildcard/implicit admin access; require actual tool-call assertions |

Production-gap protocol: report privately when security-relevant, preserve opaque
request IDs, counts, boundary timing and statuses; obtain amended approval before
changing production. Do not publicize credential data or weaken assertions.

## Current verification status — 2026-12-16

### 2026-12-17 current final lint status — all ten targets PASS

Pinned download retry succeeded with checksum verification. First lint attempt was
confirmed kernel VM OOM, not a code verdict; read-only evidence preserved. Approved
GOGC20/GOMEMLIMIT800MiB serial retry retained all linters/timeouts and passed all ten
targets exit0/0 issues. No service/VM/cache/source change. New evidence:
resume-20261217T165534Z/final-lint-low-memory-{0..9}.*. This supersedes earlier final
lint blockers for the tested scope. Refresh exact-submission Gitleaks after these
records; human/topology/compatibility/final-image/live gates still open.

### 2026-12-17 final tooling pickup — secrets PASS, lint BLOCKED

Exact11-file proposed submission redacted Gitleaks8.30.1 PASS exit0/no leaks;
checksum-verified GitHub tooling. Generated certificates preserved separately;
not full-checkout/history clearance. Documentation updates need refreshed scan,
recorded separately as final-gitleaks-after-records.*. Fixture gofmt clean.
Pinned golangci-lint2.14.0 download failed GitHub GraphQL EOF exit1, no retry/lint
run. Final configured lint remains BLOCKED; request download retry approval.
Prior tests/build/Trivy passes unchanged. Human/topology/image/live gates open.

### 2026-12-17 current security status — rebuilt Go1.27.5 binary scan PASS

Operator downloaded official schema-v2 Trivy DB using command-local SSL_CERT_FILE
removal and copied it to `/scratch/shared/trivy-cache`. Transfer checksums PASS;
DB current through2026-12-18T13:12:33Z. Exact rebuilt binary hash confirmed. Offline
rootfs scan with no ignores/severity filters exit0: obot gobinary383 packages,
stdlib v1.27.5, zero vulnerabilities. Old six stdlib findings superseded for this
binary, not erased; final-image/live acceptance not inferred. Evidence:
resume-20261217T165534Z/trivy-go1275-rootfs.*. Final-tree lint/secrets, human review
and remaining topology/compatibility/image/live gates remain open; CG14 incomplete.

### 2026-12-17 current superseding status — Go1.27.5 sandbox checks PASS

User-approved CLAUDE.md exception permits scoped CG14 ordinary/race/affected checks
and Go builds in scratch-backed sandbox. Branch refreshed to main0e467b8f2 without
changing prepared files. Checksum-verified GitHub Go1.27.5 and separately approved
module-graph metadata setup PASS; offline graph/integrity PASS. Receiver, isolation,
complete ordinary55.309s/race203.449s, nine affected packages, vet, dependency check,
Go build/metadata and final integrity all exit0. No race/failed-test/shutdown-failed
messages. Evidence: `/scratch/cg14-evidence/resume-20261217T165534Z/`.

Old Go1.27.4 findings remain historical. New main-image scan confirms Go1.27.5 and
zero vulnerabilities in both binaries, but does not cover CG14's uncommitted pins.
Current CG14 binary scan BLOCKED on absent Trivy DB (earlier bootstrap download
exit1); separately authorize DB retrieval before scanning. Final-tree lint/secrets,
human review and PREP2–7 acceptance/handoff remain open. Earlier superseded failure
and pending summaries below are history, not current verification status. Hub
owner remains authoritative; tracker untouched and CG14 not complete.

### 2026-12-17 Trivy coverage established — HIGH findings, blocked

AI-assisted, user-approved minimal cleanup removed only duplicate binary, three
tool archives and superseded initial submission copies; evidence/checksums/tools/
caches retained. Rootfs Trivy0.76.2 with telemetry/version checks disabled, offline
DB, scratch temp and no ignores: exit1, Obot gobinary383 packages covered.
Six HIGH stdlib findings at Go1.27.4: CVE-2026-97044/97047/97048/97049/97050/97053;
all list1.27.5 fixed. Security acceptance blocked, stop for private review and
separate toolchain/rebuild approval. No exception/upgrade/download/deployment made.
Logs/report/exits: /scratch/cg14-integration/evidence/cg14-trivy-rootfs.*;
minimal-cleanup.log retains exact deletions. Earlier zero-coverage scans historical,
not passes. Human review/live/image gates remain; hub tracker untouched.

### 2026-12-17 final-tree submission secrets scan — PASS, AI-assisted

User approved final-tree secrets rescan. Gitleaks8.30.1 redacted exact10 submission
files (root go.mod/sum, five Go fixtures, three Markdown records), byte-identical
scratch copies with SHA256 manifest: exit0/no leaks. Generated test key and original
finding preserved outside submission scope, not suppressed or deleted. Documentation
result entries added afterward and final rescan follows them. Evidence cg14-final-
secrets.*; no security/SCA/image clearance inferred. Hub tracker untouched.

### 2026-12-17 approved lint fixes/final-tree revalidation — PASS

AI-assisted, user-approved receiver_test.go/receiver_unit_test.go fixes: grouped
const/imports, maps.Copy and non-shadowing snapshot variable. Assertions/locking/
cleanup unchanged. All10 serial configured lint targets PASS exit0/0 issues.
Final-tree full CG14 race PASS exit0/220.951s; ordinary PASS exit0/58.885s; all nine
affected packages PASS exit0 including gateway/client21.847s. Full race1181 lines,
ordinary1141 lines: zero race reports and shutdown-failed messages. No Go changes
after PASS. Evidence lint-fixed-* and cg14-lint-fix-* under scratch evidence.
Prior lint failure superseded for tested scope; security/Trivy coverage remains
blocked, no final-image/human/live acceptance. Hub owner handoff still required.

### 2026-12-17 reviewed-key/scanner retry — AI-assisted, lint FAIL

User confirmed generated key disposition and approved lint retry/security resume.
Key preserved as test-generated evidence; exact10-file submission scan Gitleaks
PASS exit0/no leaks, original directory finding retained. Serial lint (concurrency1,
GOMAXPROCS1/GOMEMLIMIT1200MiB) produces four CG14 issues: receiver_unit_test.go import
grouping; receiver_test.go grouped constants, maps.Copy modernization and builtin
copy shadowing. Exit1, remaining package lint NOT RUN. Request two-test-file fix
approval and revalidation; do not disable linters. Trivy direct-file and directory
scans exit0 but zero language files: coverage BLOCKED, not PASS. Debug reports
temporary /tmp path and anonymous-telemetry notice; no further scan performed.
Approve scanner configuration/coverage investigation before retry; no image gate
cleared. Evidence submission-gitleaks, lint-serial-tests-e2e-cg14 and trivy reports
under /scratch/cg14-integration/evidence. Hub tracker untouched.

### 2026-12-17 lint/security tooling — blocked, AI-assisted

User approved scratch-only pinned tooling and Trivy DB retrieval. Installed
golangci-lint2.14.0, Gitleaks8.30.1, Trivy0.76.2 from checksum-verified ARM64
archives; DB download PASS. Configured affected/e2e lint killed exit137 without
verdict; suspected resource pressure unconfirmed. No retry or lint clearance.
Gitleaks directory scan exit1/private-key finding in pre-existing preserved
apiserver.local.config/certificates/apiserver.key. Only redacted metadata inspected;
key not read/exposed/deleted/suppressed. Security scan progression paused; Trivy
binary scan NOT RUN. Approval needed to classify/dispose generated fixture key or
scan exact submission files separately, retaining original finding, and approve
resource-bounded lint retry. Evidence cg14-lint.log/cg14-gitleaks.json/.log and
trivy-db-download.log under /scratch/cg14-integration/evidence. Hub tracker untouched.

### 2026-12-17 approved storage cleanup/build retry — PASS, AI-assisted

User approved scoped storage plan. Removed only stale session temp directory
/scratch/cg14-build-tmp/go-build1274969028 (736MB), after checking no active build/
test process; preserved all caches, module source, logs and unrelated files.
Unchanged offline build retry PASS exit0, no output. Binary
/scratch/cg14-integration/obot SHA256
af14991fc9030b2722163feb69efd73d75f997148f6ff1b1684e101d406e6ba9.
Offline go mod verify PASS exit0/all modules verified. Earlier linker ENOSPC and
SQLite warnings remain historical, not suppressed. Scratch3.5GB free after build.
This clears local build/integrity blockers only; lint/security/human review and
remaining regression/restart/replica/FastMCP/live gates remain. Hub tracker untouched.

### 2026-12-17 next-stage verification — affected/vet PASS, build BLOCKED

AI-assisted, user-approved next local verification. Affected ordinary packages
PASS exit0 including gateway/client21.298s; root go vet PASS exit0; existing
make check-go-security-deps PASS exit0. Scratch-output go build failed exit1 at
link mapping: no space left on device. No successful binary; sqlite3 compiler
const-qualifier warnings retained. Sequence stopped; final module integrity NOT RUN
(earlier integrity pass remains historical). After failure scratch3GB free;
cg14-build-cache9.1GB/temp736MB/modules3.2GB, no caches removed. Approve resource
plan before build retry; do not claim build PASS or suppress warning. Lint/security
tools unavailable, no installation/clearance. Logs/exits/source fingerprints:
/scratch/cg14-integration/evidence/cg14-next-verification*. Prepared race/ordinary
PASS remains valid, overall CG14 incomplete. Hub tracker untouched.

### 2026-12-17 approved fixture repair — prepared race/ordinary PASS

AI-assisted, user-approved three-file repair: environment.close removes early
servicesCancel and retains mandatory deferred cancellation after explicit cleanup.
Storage stays alive for shared SQL audit persistence. No production/dependency/
assertion/timeout change. Five deconfigure race runs PASS exit0: packages31.940s,
27.190s,33.911s,25.518s,25.126s. Full original CG14 race suite PASS exit0/222.326s;
full prepared ordinary suite PASS exit0/52.036s. All lifecycle/receiver/diagnostic
cases and explicit cleanup/child completion pass. Zero data-race warnings and zero
shutdown-failed messages in all seven full logs. Prior failures remain historical.

PREP25/26 original integrated race classes no longer block this tested prepared
tree; PREP27 fixture ordering repair verified by these runs, human review pending.
No permanent race absence, graceful nil-election worker drain or CG14 completion
claimed. Remaining affected-package/vet/build/lint/security/dependency regression,
restart/replica/FastMCP/image/live and human-review gates remain. Hub owner should
incorporate provenance and local passes without closing CG14; tracker untouched.
Evidence /scratch/cg14-integration/evidence/cg14-cleanup-repair* with full logs,
explicit exits and source fingerprints. No Go edit followed these passes.

### 2026-12-17 read-only ownership trace — fixture repair proposed

AI-assisted, user-approved read-only investigation. services/config.go514 passes
storage dbAccess.DB/SQLDB directly to gateway db.New. Storage Handler runs kinm
GenericAPIServer with servicesCtx; Kubernetes shutdown destroys stores, kinm
Strategy.Destroy closes underlying shared SQLDB. Fixture environment.close cancels
services at199 before GatewayClient.Close at212 (line numbers before diagnostics).
Production server shutdown defers servicesCancel until after GatewayClient.Close.
This establishes premature shared-storage teardown path consistent with observed
sql-database-closed failure, not dynamic proof of every closure. Proposed repair:
remove early servicesCancel, retain mandatory deferred cancellation through explicit
cleanup; no production/kinm edit. Await scoped repair approval; bounded race/full
ordinary verification and existing cleanup assertions required. PREP27 remains open.

### 2026-12-17 leaf-bounded reproduction — database closure evidenced

AI-assisted, user-approved max5 deconfigure race runs/stop first failure. Runs1–4
PASS exit0/packages27.055s/28.859s/28.392s/28.141s. Run5 FAIL exit1/package25.556s,
child24.20s/parent24.91s: categories=[mcp-audit sql-database-closed]. Fixed leaf
diagnostic now establishes sql: database is closed during MCP-audit persistence.
It does not establish who closed the database or fixture versus production cause.
PREP27 unresolved; request scoped read-only database ownership/close/cancellation
trace and an evidence-based repair plan before behavior edits. No retry/production
patch, audit disabling, cleanup assertion removal or timeout extension. Evidence:
/scratch/cg14-integration/evidence/cg14-leaf-bounded-20261217T133957Z-* with exits
and source fingerprints. Latest full race remains FAIL235.622s; hub owner handoff
required, authoritative tracker untouched.

### 2026-12-17 fixed leaf diagnostic — AI-assisted, focused PASS only

Approved return-path review identified omitted audit-update wrapper and non-sentinel
sql: database is closed leaf as diagnostic gaps, not proved causes. Test-only
classifier now covers update plus exact fixed database-closed/locked/bad-connection
messages without emitting raw text. Six race unit cases PASS exit0/package1.586s;
one deconfigure race run PASS exit0/package26.226s, child22.93s/parent24.54s.
No error recurred; PREP27 underlying cause still unknown. No further retry, production
or cleanup change. Logs/exits: /scratch/cg14-integration/evidence/cg14-leaf-unit.log
and cg14-leaf-deconfigure.log. Next scoped pickup: approve bounded reproduction
with leaf diagnostics if desired; latest full race FAIL remains unchanged.

### 2026-12-17 bounded deconfigure reproduction — FAIL, AI-assisted

User approved maximum five separate race runs, stopping first failure. Runs1–4
PASS exit0 (packages25.793s/26.880s/27.127s/28.953s); run5 FAIL exit1/package25.602s,
child24.42s/parent25.01s: gateway shutdown categories=[mcp-audit]. No DATA RACE
warnings in any full log. Stop-first-failure honored; no extra run or source edit.
Enhanced classifier did not identify underlying sentinel/driver/operation cause.
PREP27 reproducibly intermittent, still unresolved; focused passes not clearance.
Pickup: amended read-only return-path/driver review and safe leaf classification
before any further execution/repair. Logs/exits/source fingerprints under
/scratch/cg14-integration/evidence/cg14-deconfigure-bounded-20261217T132834Z-*.
Latest full race remains FAIL235.622s. Hub owner handoff required, tracker untouched.

### 2026-12-17 underlying-error diagnostic follow-up — AI-assisted

Approved read-only MCP-audit triage and test-only classifier extension implemented
in environment_test.go. Added fixed source-validation/insert/orphan/lookup labels,
known SQL/GORM sentinels and numeric Code() driver diagnostic; no raw SQL/data/error
messages emitted. Unit race cases PASS exit0/package1.779s. Focused deconfigure
race case PASS exit0/package26.519s, child23.31s/parent24.89s, explicit cleanup and
completion observed. Error did not recur; no new underlying cause established.
PREP27 remains open; latest full race verdict remains exit1/package235.622s.
No production/order/timeout/assertion changes. Pickup: approve bounded reproduction
with enhanced diagnostics, not repeated retries until a pass or speculative fix.
Evidence: cg14-underlying-diagnostic-unit.log and cg14-deconfigure-diagnostic.log
under /scratch/cg14-integration/evidence, with .exit records. Hub owner handoff
remains outstanding; no competing tracker edit or completion claim.

### 2026-12-17 full diagnostic race rerun — FAIL, AI-assisted

User approved full original command after focused diagnostic PASS. Actual
cg14_race_exit=1, package235.622s; full1224-line log has zero DATA RACE warnings.
Isolation now PASS; deconfigure child fails gateway cleanup with categories=
[mcp-audit], child28.09s/parent28.95s; removal aggregate FAIL116.12s. Rotation,
empty/deletion/revocation, CG19, concurrent configuration and diagnostics/receivers
PASS. PREP27 now localized to MCP audit persistence stage, underlying driver/error
unknown; neither context-canceled nor deadline-exceeded category observed.
No production repair or cleanup change justified yet. Stop: obtain amended safe
underlying-error diagnostic/triage plan before edits or another retry. PREP25/26
race classes absent in two full integrated runs but full acceptance remains FAIL.
Evidence /scratch/cg14-integration/evidence/cg14-race-diagnostic-20261217T130845Z.*.
Hub owner receives non-completion handoff; tracker remains untouched.

### 2026-12-17 approved safe cleanup diagnostics — AI-assisted

User approved test-only gateway-close error classification. Only
environment_test.go changed: fixed context/deadline/audit-stage categories and
three unit cases; raw error messages/data are never printed. Existing failing
cleanup assertion, ordering, timeout and production code unchanged.
Diagnostic race unit tests PASS, exit0/package1.639s. Focused isolation race run
PASS, exit0/package30.654s, child27.39s/parent29.00s; explicit cleanup and child
completion observed. Gateway error did not recur, so actual cause remains unknown.
PREP27 is intermittent across observed runs, not resolved. Earlier full suite
exit1/package206.387s remains the latest full race verdict. Obtain approval for
full-suite revalidation or bounded diagnostic repetition; no speculative cleanup
repair. Logs: /scratch/cg14-integration/evidence/cg14-cleanup-diagnostic.log and
cg14-isolation-diagnostic.log, each with explicit .exit. Hub owner remains
authoritative; no completion or production acceptance claimed.

### 2026-12-17 sandbox race execution amendment — AI-assisted

**Superseding actual result:** retry completed, `cg14_race_exit=1`, package206.387s.
Full1160-line log contains zero `WARNING: DATA RACE` reports: neither prior nah
shared-object nor WebSocket deadline/write race was observed in this one run.
This is not a passing race gate or proof of permanent absence. Isolation child
fails solely at recorded `gateway shutdown failed` (child29.08s/parent29.77s);
actual returned error remains unclassified. PREP27 is now freshly reproduced in
one child, not assumed unchanged across all children. Rotation, four removal
subtests, CG19, concurrent configuration and receiver regressions PASS, including
explicit child cleanup/completion for those passing cases. PREP25/26 integrated
race classes not observed; overall acceptance remains blocked by PREP27 and
remaining checks. Stop at scope boundary: obtain amended test-only safe diagnostic
plan before changing cleanup or production; no assertion removal/timeouts extended.
Hub owner should receive this non-completion handoff; authoritative tracker untouched.

User explicitly approved trying the original CG14 race suite in this sandbox
using existing scratch Go1.27.4, superseding the operator-local execution gate
for this run only. No installation or source/assertion change authorized.
First attempt was terminated by the harness after120s during compilation,
exit143/SIGTERM, empty test log and no captured Go-test exit. No runtime verdict.
Separate retry launched with60m harness allowance, unchanged15m Go-test timeout,
GOMAXPROCS=2 and GOFLAGS=-mod=readonly -p=1; all original package cases selected.
Offline dependencies/checksums and scratch caches/temp retained. Evidence:
`/scratch/cg14-integration/evidence/cg14-race-20261217T123516Z.*` and
`cg14-race-20261217-retry.*`. PREP25/26/27 remain open pending actual outcome.

### Latest immutable integration disposition — AI-assisted, approved scoped edit

User approved the five-file integration plan and explicitly confirmed adoption of
remotedialer's implementation commit rather than its broader merge tree. Obot
`go.mod` now replaces nah with GSA-TTS revision
`v0.0.0-20261216195307-f27b0757d54d` and remotedialer with mark-aronson revision
`v0.0.0-20261216194658-c60070503e96`. Checksum-verified downloads and targeted
offline module resolution PASS. Full offline module graph and module integrity
PASS after approved graph-metadata population; initial offline failures remain
recorded in VERIFICATION.md. No production/test Go files or assertions changed.

- PREP-25: merged PR #1 at mark-aronson/mcp-server-hub-remotedialer; integrated
  implementation `c60070503e9665e85352ee4b61210b6d047023fd` is a parent of merge
  `041555349e61c2b815807fc6448e709f25cc1f4f`. Broader merge requires Go1.27.5,
  logrus1.10.2 and includes reconnect/backoff changes; deliberately not adopted.
  Original integration race acceptance and scanner gates remain open.
- PREP-26: GSA-TTS/mcp-server-hub-nah PR #1 merge
  `f27b0757d54d3118abf36ce3e5fcdc7cd249119a` integrated. Its tree matches the
  locally tested implementation tree. Downstream race acceptance remains open.
- PREP-27: no new runtime result. Existing services cancellation before gateway
  close and generic cleanup error remain unchanged. Do not infer resolution or
  current root cause; preserve cleanup assertions and request an amended plan
  if rerun fails and safe diagnostics/production changes are needed.

Pickup: operator-local original race command and remaining verification in README;
full/race/build execution remains operator-local under AGENTS.md. Existing scratch
Go1.27.4 verified, not installed or modified. Hub cloudgov/TRACKED-WORK.md remains
authoritative and untouched; owner should incorporate these provenance/status
facts without closing CG14. No commit, push, deployment, CI edit or completion claim.

### Latest PREP-25 disposition — remotedialer-only resume

User approved scoped remotedialer work and temporary local TLS listeners.
Existing uncommitted `wsconn.go` / `wsconn_test.go` changes were preserved on
`cg14-remotedialer-deadline-backport`, HEAD
`1c09457bfdb3bbb87b80a95be4b6c73051d9f2c8`. AI read-only review confirms ping/pong
write-deadline updates now use the WriteMessage mutex. Existing TLS regression
exercises concurrent ping/pong and message writes. No Go edits made this resume;
nah and Obot Go/module files untouched.

PREP-25 status: **repository tests/race/vet/build PASS; review/integration gates
remain open**, not closed. User subsequently approved downloading needed pinned
modules into `/scratch`. At `2026-12-16T19:42:07Z`, download and module verification
passed; focused ping/pong race regression passed ten runs (1.352s), ordinary full
suite passed (1.397s), full race/coverage suite passed (3.264s, root coverage 64.5%),
vet and build passed. Formatting/diff checks passed; go.mod/go.sum unchanged.
Cache: `/scratch/remotedialer-go` (54 MB modules, 325 MB build cache). Earlier
offline setup failure remains preserved in VERIFICATION.md, now superseded for
repository execution. Security scanners remain unavailable; no security clearance.

Timeout/Close regression follow-up approved and implemented in `wsconn_test.go`.
At `2026-12-16T19:44:41Z`, all TestWSConn cases passed 20 race runs (3.364s), ordinary
suite passed (1.278s), full race suite passed (3.099s, root coverage 65.2%), vet/build
and formatting/diff checks passed. Tests cover timeout while write-locked, queued
writer completion, read/Close interaction, Close independent of write mutex,
post-Close message/control errors and ping/pong handler error completion. No further
production edits. Read-start signaling does not prove the reader reached a kernel
blocking call before closure. Existing timeout bounds the caller but does not cancel
the queued write; this behavior is asserted, not changed or endorsed as cancellation.

Pickup: human review and security scanner gates remain. Separately approve immutable
Obot integration and rerun the
original CG14 race cases without suppressions. No commits, pushes or deployment.
This supersedes earlier PREP-25 statements that repair was unapproved, not prior
failure evidence. The CG14 race gate remains unresolved.

### Latest PREP-26 disposition — nah-only resume

**Superseding verification:** user approved missing-module downloads to `/scratch`.
Checksum-enabled download succeeded without changing nah `go.mod`/`go.sum`.
Offline focused regressions, router race tests repeated ten times, full repository
ordinary/race suites, vet, build and module integrity all PASS, exit 0. Actual
commands and outputs are recorded in VERIFICATION.md. PREP-26 is now **locally
tested; pending configured lint/security scans, human review and approved immutable
integration**, not closed. Original CG14 race acceptance remains unexecuted.
The missing-module blocker below is historical and resolved for nah.

User approved the nah-only source/test review and verification scope. Existing
uncommitted changes in `mcp-server-hub-nah` were preserved: `pkg/router/trigger.go`
copies at enqueue using the existing `toObject` helper; `trigger_test.go` and
`handler_test.go` cover snapshot isolation, matching, coalescing, deletion/nil,
concurrent caller mutation and handler enqueue-before-status-save ordering.
Read-only inspection confirms this is the shared-object ownership boundary; no
new API, dependency, global lock or generated-object change is introduced.

PREP-26 status: **source repair present; runtime verification BLOCKED**, not closed.
At `2026-12-16T19:38:05Z`, sandbox Go was 1.27.3 (sufficient for nah's 1.26.4
requirement). Focused offline tests exited 1 before compilation because required
modules were absent; `GOPROXY=off` prevented retrieval. Formatting and tracked-diff
whitespace checks passed. Lint/security tools were unavailable. Race/full tests,
vet/build and original CG14 integration race acceptance remain unverified.

Pickup: run the exact nah commands in VERIFICATION.md with an already populated
module cache, or obtain explicit dependency-download approval. Human source review
and approved immutable integration are still required before the original CG14
race suite can establish acceptance. No remotedialer, CG14 Go/module, CI, commit,
push or deployment changes were made in this resume. This supersedes earlier
PREP-26 statements that source repair lacked approval, not their failure evidence
or any PREP-25/27 scope restrictions.

Affected ordinary package tests PASS, explicit exit0; durations in VERIFICATION.md.
Read-only race/cleanup triage approved. PREP-25/26 remain blocked on pinned source
ownership/locking inspection and owner assignment, not an authorized fix. PREP-27
has a separate fixture early-service-cancellation hypothesis; requires exact safe
error evidence and amended fixture plan before changes. No production/dependency
edits, downloads or race suppression. Ordinary package PASS does not clear race gate.

**New blocking race result:** operator race suite FAIL, explicit exit1,
package149.942s. Non-race suite PASS remains valid but insufficient for completion.
Implementation halted; no production/dependency change authorized. Private owner
handoff required for the following evidenced findings; do not create public security
issues or treat third-party stack locations as proved root causes.

| Record | Evidence / blocker | Pickup trigger / concrete action |
|---|---|---|
| PREP-25: WebSocket deadline/write race | Race detector identifies gorilla flushFrame versus SetWriteDeadline through pinned remotedialer composite-tunnel paths during calls | Human-approved read-only source triage/owner assignment; separately approve any Obot/dependency remediation; rerun identical race cases after reviewed fix without suppressions |
| PREP-26: controller shared-object race | Race detector identifies status-response zeroing versus nah matcher/trigger reads of MCPServer | Human-approved read-only ownership/aliasing triage with controller owner; separately approve any production/dependency repair; rerun same race suite |
| PREP-27: race-run gateway shutdown errors | Multiple children report gateway shutdown failed; actual safe error classification absent | Approve test-only secret-free diagnostic plan if needed; distinguish cleanup failure from race; retain cleanup assertions and capture actual reason |

### Read-only triage disposition — 2026-12-16

PREP-26 updated: confirmed enqueue ownership defect. Trigger queues req.Object by
reference before save/status decoder mutates it; asynchronous matcher reads the
same pointer. Blocked on human owner and separately approved nah source/test plan.
Pickup: reviewed deep-copy-at-enqueue design preserving nil deletion markers,
coalescing/field selectors and race regressions; inspect other aliases, then approve
immutable integration separately. No CG14 module or production patch authorized.

- PREP-25: pinned remotedialer source confirms SetWriteDeadline in ping/pong handlers
  bypasses the mutex used by WriteMessage. Blocked on dependency-owner review and
  separately approved exact source/tests/immutable integration plan. Pickup: human
  assigns owner and approves synchronization scope plus ping/pong/timeout/Close
  regressions; no CG14 dependency patch or module-cache edits.
- PREP-26: pinned nah save/subresource paths mutate req.Object; asynchronous matcher
  reads pending pointers. Enqueue/reference boundary still pending. Pickup: inspect
  Trigger enqueue and handler ordering, then approve separate ownership/snapshot
  repair if evidence supports it. No generated API/global locking workaround.
- PREP-27: early fixture services cancellation remains independent cleanup candidate.
  Pickup: approve test-only safe error classification and cleanup-order plan after
  tracing storage/audit lifetime; do not disable audit queues or extend timeouts to
  hide failure. Human owner coordinates all records with existing hub work.

PREP-1 blocked on race disposition as well as pending affected-package/lint/build/
security/human review. Tracker owner should cross-check existing records before
assigning new work; these local records preserve findings without competing hub edits.

**Latest superseding result:** corrected complete selected CG14 suite PASS, explicit
exit0, package15.743s. Concurrent configuration child1.68s/parent1.76s and snapshot
regression PASS. PREP-22/23/24 no longer block the prepared local suite; preserve
earlier failure history. No Go source changes after PASS. PREP-1 still needs race,
affected packages/integration, lint/build/security and human review; full local
log attachment required for handoff. Existing restart/replica/legacy/image/live
gates and hub-owner coordination remain open. No CG14 completion claimed.

Latest full prepared suite FAIL, explicit exit1, package166.842s. Concurrent
configuration child31.50s/parent31.61s failed; actual assertion and earlier test
outcomes not supplied. Receiver tests passed. This supersedes full-suite-rerun
pending status, not the separate focused isolation PASS.

| Record | Status / blocker | Pickup trigger / concrete action |
|---|---|---|
| PREP-22: concurrent configuration failure | Full suite exit1; child failure reason omitted, no cause established | Obtain preceding diagnostic/result lines or focused full-output rerun; preserve failure, distinguish fixture vs production before edits; amended approval for any production gap |
| PREP-23: stale decoded status | Full output shows deconfigure/empty/CG19/concurrent-reset wait failures; omitempty JSON decoding reused true state. Fresh snapshot correction/regression drafted | Rerun no-listener snapshot regression and full CG14 suite; retain required-missing and stale-forwarding assertions |
| PREP-24: deletion observation | Full output deletion wait fails using API404 only; resource absence may map to403. StorageNotFound then API-denial check drafted | Verify actual storage disappearance and unchanged upstream interval; no assertion accepting403 alone as deletion evidence |

Corrected focused isolation PASS, explicit exit0: child1.92s, parent2.01s,
package4.650s. PREP-9/12/14/16/20/21 no longer block this focused case. PREP-19
subprocess completion/containment observed, not graceful worker drain. Earlier
nil-election signaling failures remain recorded separately. PREP-1 still needs
remaining lifecycle/race/affected integration/lint/build/security/human review.
Pickup now: complete CG14 suite operator-local with approved service scope and
downloads disabled. Restart/replica/legacy/image/live gates remain blocked; CG14
is not complete. Hub owner receives these status facts, no competing tracker edit.
