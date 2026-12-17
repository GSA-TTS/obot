---
title: "CG-14 preparation verification transcript"
description: "Actual static checks and explicit blocked runtime verification"
status: draft
tier: 2
last_updated: "2026-12-17"
related_files: ["README.md", "TRACKED-WORK.md"]
---

# Verification transcript — AI-assisted draft

Approved mode: scoped edit, eight new files only. Source baseline
`48f6fa27c8f37d8420245de423d85544a2219fbf`. No dirty CG28 files copied.

## Observed commands

### 2026-12-17 final configured lint — lower-memory retry PASS

User-approved pinned lint download retry PASS; golangci-lint2.14.0 Linux ARM64
archive SHA256 `ee7ec5f3453d15ddf106fae5a4d6c71737712348a979d1fe9cd52ec7ea299bae`
matches GitHub digest and published manifest. First serial CG14 run with
GOMEMLIMIT1200MiB was killed SIGKILL (child -9, runner247), empty log, no lint
verdict. Approved read-only diagnostics confirm kernel global VM OOM at18:12:13,
victim golangci-lint PID25350, anon-rss2463596KiB, approximately3.8GiB RAM/no swap.
No services stopped, swap/VM changes, cache deletion or source fixes.

User approved one lower-memory retry: GOGC20/GOMEMLIMIT800MiB/GOMAXPROCS1, Go1.27.5,
offline readonly-p1 scratch caches, concurrency1, e2e tag and unchanged configured
linters/10m timeout. All ten original targets PASS exit0, each log says0 issues:
CG14, vmcp, authz, handlers, mcpgateway, mcpgateway/oauth, mcp, safehttp, tunnel,
gateway/client. Prior OOM evidence preserved, not a successful lint result. New
logs/commands/exits: final-lint-low-memory-0 through9; diagnostics in
lint-memory-investigation/, under resume evidence. No Go/module/assertion change.
Final submission secrets scan must be refreshed after these record updates;
its separately retained final-gitleaks-after-lint evidence determines that result.
Human review and topology/compatibility/final-image/live acceptance remain open.

### 2026-12-17 final secrets PASS; final lint tooling BLOCKED

User approved final lint/secrets. Neither tool existed in current scratch setup.
Previously approved pinned GitHub tooling restoration: golangci-lint2.14.0 release
download FAIL exit1, GitHub GraphQL EOF; no retry or lint run, final lint BLOCKED.
Independent Gitleaks8.30.1 download PASS; archive SHA256
`e4a487ee7ccd7d3a7f7ec08657610aa3606637dab924210b3aee62570fb4b080`
matches GitHub asset digest and published manifest; extracted binary version PASS.

Exact11 proposed submission files (CLAUDE.md, root go.mod/sum, five Go fixtures,
three Markdown records) copied byte-identically and SHA256 fingerprinted. Redacted
Gitleaks dir scan exit0/no leaks,198458 bytes. Preserved test-generated certificate
artifacts excluded from submission scope, not deleted or suppressed; no checkout
history/full-tree clearance claimed. Evidence final-tooling.json,
final-submission-sha256.json, final-gitleaks.json/.log/-command.json in resume evidence.
Go1.27.5 gofmt -l on fixtures produced no output; diff whitespace check PASS.
These documentation result updates require a refreshed exact-submission rescan;
its separate -after-records evidence must be checked before final-tree clearance.
No Go/module/assertion edit. Final lint, human and remaining acceptance gates open.

### 2026-12-17 operator-transferred current Trivy DB — rebuilt binary scan PASS

Following the operator-side AGENTS.md guidance, user downloaded the official GHCR
schema-v2 database with SSL_CERT_FILE unset for that command only and copied it
into shared sandbox cache `/scratch/shared/trivy-cache/db`. Agent checksum check
against operator-provided SHA256SUMS PASS for trivy.db and metadata.json. Metadata:
UpdatedAt2026-12-17T13:12:33.173774472Z, DownloadedAt2026-12-17T18:03:21.408Z,
NextUpdate2026-12-18T13:12:33.173774061Z. Database current at scan time; no insecure
TLS option, suppression or stale-DB acceptance. Shared cache serves this sandbox's
other agents/worktrees; not separate sandbox instances.

Binary SHA256 recheck matches the recorded Go1.27.5 build. Scratch35GB free and
approximately2.5GiB available memory before scan. Trivy rootfs, scratch temp,
GOMAXPROCS1/GOMEMLIMIT1200MiB, telemetry/version checks disabled, current shared DB,
offline/skip-db-update, ignorefile /dev/null, vuln scanner, all packages and JSON:
exit0. Actual coverage: one language file, target obot, Type gobinary,383 packages,
stdlib v1.27.5, zero reported vulnerabilities at any severity. This supersedes the
old six Go1.27.4 findings for this exact rebuilt binary; not a final-image scan.

Evidence: `trivy-go1275-rootfs.json`, `trivy-go1275-rootfs.log` and
`trivy-go1275-rootfs-command.json` under the resume evidence directory. Prior GHCR
download EOF and obsolete GitHub release assessment remain retained. Final-tree
lint/secrets, independent human review, restart/replica/FastMCP/final-image/live
acceptance still required; CG14 not complete and hub tracker untouched.

### 2026-12-17 sandbox resume with Go 1.27.5 — selected verification PASS

User approved the scoped sandbox exception, including Go builds; `CLAUDE.md`
records its resource, offline-execution and stop-on-failure requirements. Prepared
files were copied and SHA256 fingerprinted before fast-forwarding from PR62 baseline
`48f6fa27c` to main `0e467b8f2b45a2105950d14a06e39cebb80ec631`. All11 prepared files
remained byte-identical through refresh and setup. No lifecycle assertion changed.

Official go.dev metadata retrieval failed exit7. User approved GitHub instead:
actions/go-versions release `1.27.5-48338844906`, Linux ARM64 archive SHA256
`09768b1ef529e44403144086643f94a50124bad4fc27b25454e887882dfa18d4`, verified against
both asset digest and published manifest. Initial manifest check rejected uppercase
hex; case-normalized verification passed, with no archive mismatch. Scratch Go
version probe PASS: go1.27.5 linux/arm64. Default toolchain unchanged.

Network-enabled module download PASS; first offline graph lookup FAIL due to missing
metadata. Separately approved online graph population, offline graph recheck and
module integrity all PASS. Module files remained unchanged. Tests/build used
GOTOOLCHAIN=local, GOPROXY=off, GOWORK=off, GOFLAGS='-mod=readonly -p=1',
GOMAXPROCS=2, GOMEMLIMIT=1800MiB and scratch module/build/temp paths. Lifecycle
execution used OBOT_CG14_EXECUTE=approved-local. Each stage checked memory/storage
and retained the exact command, environment, UTC times, full log and exit code.

| Stage | Actual result |
|---|---|
| Receiver tests, e2e/3m | exit0; package0.269s |
| Focused isolation, e2e/3m | exit0; package7.107s |
| Complete selected ordinary lifecycle suite, e2e/10m | exit0; package55.309s |
| Complete CG14 race suite, e2e/15m | exit0; package203.449s |
| Nine affected packages | all PASS, exit0; gateway/client21.137s |
| Root go vet -p=1 ./... | exit0 |
| make check-go-security-deps | exit0 |
| Go build -p=1 -trimpath -tags=kustomize_disable_go_plugin_support | exit0 |
| go version -m on built Obot | exit0; go1.27.5 |
| Final offline go mod verify | exit0 |

Race/ordinary logs contain no WARNING: DATA RACE, failed-test or shutdown-failed
messages. Build SHA256:
`63d5a7b59569eb74c1ce8041c68c3aadac5d544d6cd110e387269093160f1700`.
Scratch after execution:37GB free. Evidence and binary:
`/scratch/cg14-evidence/resume-20261217T165534Z/`; runner `verify.py` retains exact
stage scope. This was not an unrelated full-repository test run or container build.

The separate main-image workflow50096522961 scan reports zero vulnerabilities and
Go1.27.5 in both Obot and Login.gov provider. Its published gateway digest is
`sha256:8075d8568cb80ea1e9a50c7e33619ed5b6c14844080fa654915bc4ea08a359eb`, using
provider digest `sha256:40915063e2367524e8591afcccad8d084f7cbdf84cafd6e17d06dd8f04265355`.
That image does not contain these uncommitted CG14 dependency replacements.
The rebuilt CG14 binary still requires its own vulnerability scan: current scratch
Trivy database is absent; the earlier bootstrap DB download failed exit1. No
zero-coverage or missing-DB result is a security PASS. Final-tree lint/secrets,
human review, restart/replica/FastMCP/image/live gates remain outstanding. No
graceful nil-election worker-drain or CG14 completion claim; hub tracker untouched.

### 2026-12-17 approved minimal cleanup and Trivy binary coverage — FAIL

AI-assisted, user approved minimal cleanup and coverage continuation. Removed exact
duplicate binary-scan/obot (SHA256 matched retained build), three installed-tool
tar.gz archives and superseded submission-scan copies. Checksum manifests, tool
binaries, final submission copies, all caches/database/logs/rollback copies retained.
Audit /scratch/cg14-integration/evidence/minimal-cleanup.log; scratch2.9GB free.
Read-only pinned Trivy source confirms Go-binary analyzer; telemetry docs confirm
--disable-telemetry. No tool installation/update or application edit.

TMPDIR=/scratch/cg14-build-tmp GOMAXPROCS=1 GOMEMLIMIT=1200MiB
TRIVY_DISABLE_TELEMETRY=true trivy rootfs --disable-telemetry
--cache-dir /scratch/cg14-tools/trivy-cache --skip-db-update --offline-scan
--skip-version-check --ignorefile '' --scanners vuln --list-all-pkgs --format json
--output /scratch/cg14-integration/evidence/cg14-trivy-rootfs.json --exit-code1
/scratch/cg14-integration: trivy_rootfs_exit=1, language files1. Report confirms
Target obot, Type gobinary,383 packages, six HIGH findings, all in stdlib v1.27.4:
CVE-2026-97044, CVE-2026-97047, CVE-2026-97048, CVE-2026-97049,
CVE-2026-97050, CVE-2026-97053. Each lists fixed Go1.27.5; other fixed line1.26.12
listed except97050. No ignores or severity filters applied. Actual exploitability
not assessed; these are scanner findings requiring security review, not public
issue filing. Stop progression: no independent toolchain remediation/rebuild.
Full report/log/exit retained at cg14-trivy-rootfs.*. No final-image scan inferred;
binary coverage alone does not meet image acceptance. Earlier zero-coverage exit0
results remain invalid as security passes. Existing lint/tests/secrets/build passes
do not clear vulnerability gate. Obtain separate approved compatible-toolchain
rebuild/reverification plan. Hub tracker untouched; final static checks follow.

### 2026-12-17 final-tree exact-submission secrets rescan — PASS

AI-assisted, user approved final-tree secrets rescan. Copied exact10 files:
go.mod/go.sum, five CG14 Go files, three Markdown records, byte-for-byte checked
and SHA256 fingerprinted into /scratch/cg14-tools/final-submission-scan-20261217.
Gitleaks8.30.1 dir --redact=100 --report-format=json on that directory:
final_secrets_exit=0, no leaks found,174756 bytes. Reports/log/exit/source manifest
retained at /scratch/cg14-integration/evidence/cg14-final-secrets.*.
Pre-existing test-generated key and original directory finding preserved separately;
exact submission scope is not full checkout/history clearance. No Go/module edit,
suppression, deletion or scanner configuration change. This documentation-only
result increment is followed by refreshed exact copies and final scan to include
the records themselves; same evidence prefix with -after-records retained.
Trivy coverage/human/live/image gates still open. Static checks follow.

### 2026-12-17 approved lint-only fixture fixes — final-tree PASS

AI-assisted, user approved fixes and lint/affected tests. Only receiver_test.go and
receiver_unit_test.go Go edits: standard-library maps.Copy, rename snapshot local,
group global const and third-party imports. Existing mutex/snapshot ownership,
assertions/cleanup unchanged. gofmt -w and diff whitespace checks PASS.

golangci-lint2.14.0 serial run --concurrency=1 --build-tags=e2e, GOMAXPROCS1,
GOMEMLIMIT1200MiB, offline scratch caches: all10 targets exit0/0 issues: CG14,
vmcp, authz, handlers, mcpgateway, mcpgateway/oauth, mcp, safehttp, tunnel,
gateway/client. Full configured linters retained, no exclusions/CI edits.
After lint, GOMAXPROCS2 and OBOT_CG14_EXECUTE=approved-local, same readonly-p1/
scratch Go1.27.4/offline environment:

| Command | Actual result |
|---|---|
| go test -race -count=1 -v -tags=e2e -timeout=15m ./tests/e2e/cg14 | race_exit=0, package220.951s |
| go test -count=1 -v -tags=e2e -timeout=10m ./tests/e2e/cg14 -run '^TestCG14' | ordinary_exit=0, package58.885s |
| Same nine affected packages previously recorded, go test -p=1 -count=1 -timeout=10m | affected_exit=0; vmcp0.064s, authz0.283s, handlers20.586s, gateway5.771s, gateway/oauth4.663s, mcp5.414s, safehttp0.410s, tunnel0.970s, gateway/client21.847s |

Full-log inspection race1181 lines/ordinary1141: zero WARNING: DATA RACE and zero
shutdown failed messages. All original cases retained. No Go edits followed PASS.
Logs/exits under /scratch/cg14-integration/evidence/lint-fixed-* and cg14-lint-fix-*.
Preflight967MB scratch free; after checks3.5GB (tool temporary cleanup), no manual
cache deletion. Earlier build/vet/integrity passes remain for unchanged production/
modules, no new build performed. Exact-submission Gitleaks previous PASS precedes
these fixes; not silently relabeled as final-tree scan. Trivy coverage remains
blocked. No human/image/live clearance or CG14 completion. Hub tracker untouched.
Final static/document checks follow records update.

### 2026-12-17 reviewed generated key and bounded scanner retry — lint FAIL

AI-assisted, user confirmed test-generated key disposition, lint retry and security
resume. Preserved key/original finding; copied exact10 submission files (go.mod/sum,
five fixture Go files, three Markdown records) into scratch submission-scan.
Gitleaks dir --redact=100 --report-format=json on that exact scope: exit0/no leaks,
168886 bytes. Separate scope, not erasure of original directory finding.

Serial golangci-lint2.14.0 run --concurrency=1 --build-tags=e2e ./tests/e2e/cg14,
GOMAXPROCS1/GOMEMLIMIT1200MiB/offline scratch caches: exit1/four actual issues:
receiver_unit_test.go7 goimports grouping; receiver_test.go15 grouper const;
receiver_test.go53 modernize mapsloop; receiver_test.go51 revive builtin copy
shadowing. Remaining package lint not attempted after first failure. No fix or
suppression; request approved two-test-file increment plus records/revalidation.

Trivy0.76.2 filesystem with populated DB, --skip-db-update --skip-java-db-update
--offline-scan --skip-version-check --ignorefile '' --scanners vuln --format json
--exit-code1: direct binary and byte-identical directory copy each exit0, Number of
language-specific files num=0. Coverage not established, neither is a PASS. Debug
inspection also reports /tmp process directory and anonymous telemetry notice;
actual network delivery not established. Stop further calls pending configuration/
coverage review. go version -m confirms Go1.27.4 and module metadata in249MB binary.
DB metadata UpdatedAt2026-12-17T13:12:33.173774472Z,
DownloadedAt2026-12-17T14:47:46.225793435Z. No ignores applied. Scratch1.3GB free
before directory copy; no cache deletion. Reports/logs: cg14-submission-gitleaks,
lint-serial-tests-e2e-cg14, cg14-trivy-binary, cg14-trivy-binary-directory and
cg14-trivy-debug under /scratch/cg14-integration/evidence. No source/CI changes,
lint/security/image clearance or completion claim. Final static checks follow.

### 2026-12-17 approved pinned lint/security tools — blocked results

AI-assisted; user approved scratch-only three pinned tools and Trivy DB retrieval.
HTTPS release archives verified against published SHA256 manifests, extracting
only binaries into /scratch/cg14-tools/bin; no global/toolchain/dependency/CI change.
- golangci-lint2.14.0 archive SHA256 ee7ec5f3453d15ddf106fae5a4d6c71737712348a979d1fe9cd52ec7ea299bae.
- Gitleaks8.30.1 archive SHA256 e4a487ee7ccd7d3a7f7ec08657610aa3606637dab924210b3aee62570fb4b080.
- Trivy0.76.2 archive SHA256 ab9d51f86e6a5fb936f605faff6b593ac51bc378fff4d3e8b9d58358b9c367c3.
All version probes succeeded. Trivy --cache-dir /scratch/cg14-tools/trivy-cache
image --download-db-only: exit0; mirror.gcr.io/aquasec/trivy-db:2 downloaded.

Configured golangci-lint run --concurrency=2 --build-tags=e2e on CG14 and affected
packages (same selection as affected tests): exit137, process killed; no lint
diagnostics/verdict. Cause not confirmed, possible resource pressure. Scratch
Go1.27.4/offline/readonly-p1/GOMAXPROCS2 and scratch lint cache used. No retry.

Gitleaks dir --redact=100 --report-format=json --report-path=/scratch/cg14-integration/
evidence/cg14-gitleaks.json tests/e2e/cg14: exit1; one private-key finding in
tests/e2e/cg14/apiserver.local.config/certificates/apiserver.key lines1–27.
This pre-existing generated fixture directory was already preserved as evidence.
Only redacted RuleID/path/line/entropy metadata inspected; actual key not read,
printed, removed or excluded. Security progression paused for user review; no
public issue filed, no scanner suppression. Exact-submission scan or scoped
disposal requires approval and cannot erase original finding. Trivy binary scan
NOT RUN. No lint/security clearance. Logs/exits retained in cg14-lint.log,
cg14-gitleaks.log/.json, trivy-db-download.log and adjacent exit files. Request
resource-bounded lint retry plan and generated-key disposition before continuation.
Hub tracker untouched; final document/static checks follow.

### 2026-12-17 approved storage cleanup and unchanged build retry — PASS

AI-assisted, user approved storage plan. Inspected session temp/cache sizes and
active processes; no compiler/test remained. Removed only exact stale directory
/scratch/cg14-build-tmp/go-build1274969028 (736MB) with path/symlink guards. Audit
entry retained in /scratch/cg14-integration/evidence/build-storage-cleanup.log.
All module/build caches, evidence and unrelated files preserved. Scratch free
increased3.0GB to3.7GB; after build3.5GB. No source/module/flag changes or tool install.

Same scratch Go1.27.4/offline/readonly-p1/GOMAXPROCS2 environment:
- go build -p=1 -trimpath -tags=kustomize_disable_go_plugin_support
  -o /scratch/cg14-integration/obot .: build_retry_exit=0, no output.
- sha256sum /scratch/cg14-integration/obot:
  af14991fc9030b2722163feb69efd73d75f997148f6ff1b1684e101d406e6ba9.
- go mod verify: integrity_exit=0, all modules verified.

Full logs/exits: /scratch/cg14-integration/evidence/cg14-build-retry.log and
cg14-integrity-after-build.log, adjacent .log.exit. Earlier ENOSPC failure and C
warnings retained; warm-cache retry success does not erase them. No binary executed
or deployed; direct scratch build uses repository build tag but not make build's
version ldflags. Existing build security-dependency check already PASS.
Local build/integrity now PASS; lint/security/human review and remaining acceptance
gates not cleared. Hub tracker untouched. Final documentation/static checks follow.

### 2026-12-17 next local verification — build resource failure

AI-assisted, user approved next checks, no source/module change. Preflight scratch
6GB free, approximately2.4GiB available RAM/no swap. Scratch Go1.27.4, offline
GOPROXY=off/GOSUMDB=sum.golang.org/readonly-p1/GOMAXPROCS2 environment unchanged.

| Command | Actual explicit result |
|---|---|
| go test -p=1 -count=1 -timeout=10m ./pkg/vmcp/... ./pkg/api/authz ./pkg/api/handlers ./pkg/api/handlers/mcpgateway/... ./pkg/mcp ./pkg/safehttp ./pkg/tunnel ./pkg/gateway/client | affected_exit=0; vmcp0.069s, authz0.187s, handlers17.965s, gateway5.172s, gateway/oauth4.023s, mcp5.606s, safehttp0.429s, tunnel0.946s, gateway/client21.298s |
| go vet -p=1 ./... | vet_exit=0, no output |
| make check-go-security-deps | build-security_exit=0, no output |
| go build -p=1 -trimpath -tags=kustomize_disable_go_plugin_support -o /scratch/cg14-integration/obot . | build_exit=1; linker mapping output file failed: no space left on device |
| go mod verify | NOT RUN: sequence stopped on build failure; earlier pass not rerun |

Build also emitted two github.com/mattn/go-sqlite3 C const-qualifier warnings;
retained, not suppressed or classified as clearance. No binary at requested path.
Read-only storage probe after failure:3GB free of20GB, cg14-build-cache9.1GB,
cg14-build-tmp736MB, go-mod3.2GB, nah-build-cache1.9GB, remotedialer-go386MB.
No deletion/cache clean/automatic retry. Request approved resource plan before
retry. All configured lint/security tools probed unavailable (golangci-lint,
govulncheck, gitleaks, gosec, trivy, staticcheck); no installation or scan PASS.
Evidence /scratch/cg14-integration/evidence/cg14-next-verification-{affected,vet,
build-security,build}.log and .log.exit; prefix.meta source hashes/time/storage.
Static diff check after failure PASS; final documentation validation follows.
Earlier prepared race/ordinary passes remain valid; overall CG14 not complete.
Authoritative hub tracker untouched, no commit/push/deployment/CI edits.

### 2026-12-17 approved fixture ordering repair — PASS, AI-assisted

User approved environment_test.go plus these two records. Removed early services
cancellation; existing defer e.servicesCancel remains mandatory. Shared storage
SQL pool stays alive through explicit gateway audit cleanup, mirroring production
lifetime ordering. No production/dependency/assertion/timeout change or suppressed
audit queue. Preflight8.9GB scratch available, approximately2.3GiB RAM/no swap.
gofmt -w and git diff --check PASS. Same scratch Go1.27.4/offline/readonly-p1/
GOMAXPROCS2 environment; fail-first sequencing respected, all stages passed.

| Command/check | Actual explicit exit/result |
|---|---|
| Five separate go test -race -count=1 -v -tags=e2e -timeout=3m ./tests/e2e/cg14 -run '^TestCG14CredentialRemovalLifecycle$/^deconfigure$' | All exit0; packages31.940s/27.190s/33.911s/25.518s/25.126s |
| OBOT_CG14_EXECUTE=approved-local go test -race -count=1 -v -tags=e2e -timeout=15m ./tests/e2e/cg14 | cg14_race_exit=0, package222.326s |
| OBOT_CG14_EXECUTE=approved-local go test -count=1 -v -tags=e2e -timeout=10m ./tests/e2e/cg14 -run '^TestCG14' | cg14_ordinary_exit=0, package52.036s |

Full race output1181 lines, ordinary1144 lines. All seven logs have zero WARNING:
DATA RACE and zero shutdown failed messages. Full race parent timings: isolation
30.98s, rotation28.98s, removal107.09s, CG1928.20s, concurrent25.46s; diagnostics/
receivers PASS. Ordinary parents7.35s/6.54s/25.30s/5.92s/6.61s respectively. Passing
lifecycle runs retain cleanup/completion checks. Rotation observations race144ms
reconcile/1540ms first-new and ordinary43ms/156ms, one attempt each; not an SLA.

Evidence /scratch/cg14-integration/evidence/cg14-cleanup-repair-focused-1.log through
-5.log, -race.log, -ordinary.log, adjacent .log.exit; cg14-cleanup-repair.meta
records UTC/toolchain/baseline/source SHA256/resource checks. No Go changes after
PASS. This supersedes current prepared full-suite FAIL, not historical evidence.
PREP27 fixture repair verified on this tree, human review pending. PREP25/26 prior
race classes absent with immutable integrated dependencies; no permanent absence
claim. Remaining affected-package/vet/build/lint/security/dependency regression/
restart/replica/FastMCP/live acceptance not established. CG14 not complete.
Rollback only approved ordering increment if review requires, preserving prior
work/evidence. Hub owner handoff remains required; tracker untouched. Final static
and document checks follow documentation-only updates.

### 2026-12-17 read-only database ownership trace — repair plan pending

AI-assisted, user-approved read-only source inspection; no runtime/source edit.
- Obot services/config.go501 starts storage with servicesCtx;514 builds gatewayDB
  from the same dbAccess.DB and dbAccess.SQLDB, not an independent pool.
- storage/server.go122 calls minkServer.Handler(ctx); pinned kinm
  v0.0.0-20260903173654-2231aa14b6a7 pkg/server/server.go204–208 runs Kubernetes
  generic API server with that context.
- Kubernetes apiserver v0.36.2 genericapiserver.go542 defers Destroy;843 registers
  API group storage destruction;101–104 invokes store.Destroy. Kinm stores/complete
  forwards strategy destruction; pkg/db/strategy.go530–535 invokes db.Close;
  pkg/db/db.go29–30 closes shared sqlDB.
- Fixture cancels services before gateway audit close. Gateway client.CloseContext
  flushes MCP audit records before its own db.Close. Thus concurrent storage-server
  destruction can close the shared pool first, matching fixed sql-database-closed
  observation. This is a source-established path, not captured live close-stack.
- Production pkg/server/server.go101–102 defers servicesCancel;143–145 drains
  GatewayClient before that deferred services teardown. No same premature ordering
  identified there; no production repair requested on this evidence.

Proposed scoped fixture repair: remove early servicesCancel in environment.close,
retain existing deferred mandatory cancellation after all explicit cleanup; update
associated comment. Preserve subprocess containment, every explicit cleanup error,
audit queues and timeouts. Await user approval before edit. Verify focused deconfigure
five race runs stop first failure, then full original race and prepared ordinary
suite; any failure stops progression. Update local records, not authoritative hub
tracker. No production/dependency/API/architecture change proposed.

### 2026-12-17 bounded leaf reproduction — FAIL; SQL database closed

AI-assisted, user-approved up to5 separate deconfigure race runs, stop first
nonzero exit. Preflight8.9GB scratch free/approximately2.4GiB available RAM/no swap;
gofmt/diff checks PASS. Same scratch Go1.27.4/offline/readonly-p1/GOMAXPROCS2
environment. Each command:

```bash
OBOT_CG14_EXECUTE=approved-local go test -race -count=1 -v -tags=e2e -timeout=3m ./tests/e2e/cg14 -run '^TestCG14CredentialRemovalLifecycle$/^deconfigure$'
```

| Run | Actual explicit exit/result |
|---|---|
| 1 | 0; PASS package27.055s, child23.75s/parent25.42s |
| 2 | 0; PASS package28.859s, child25.49s/parent27.15s |
| 3 | 0; PASS package28.392s, child25.12s/parent26.71s |
| 4 | 0; PASS package28.141s, child23.76s/parent25.67s |
| 5 | 1; FAIL package25.556s, child24.20s/parent24.91s; gateway shutdown failed categories=[mcp-audit sql-database-closed] |

Fixed leaf equality establishes underlying sql: database is closed error during
MCP-audit persistence. Closure owner/timing and fixture-versus-production cause
not yet established. First-failure stop honored; no extra retry or behavior/source
change between runs. Full logs and .log.exit files:
/scratch/cg14-integration/evidence/cg14-leaf-bounded-20261217T133957Z-1.log through
-5.log; prefix.meta retains timestamps/source hashes/storage. No raw error/SQL/audit
data emitted by diagnostic. Request scoped read-only database ownership/close/
cancellation trace and repair plan before edits. PREP27 and full race acceptance
remain open; latest full race FAIL235.622s. Hub tracker untouched. Final full-log
classification and static/document checks follow.

### 2026-12-17 fixed leaf classification — AI-assisted; focused PASS

User approved read-only remaining return-path review and safe leaf diagnostics.
Read mcpauditlog.go response update path: wrapper failed to update audit log with
response data was missing from classifier. sql: database is closed is not matched
by sql.ErrConnDone sentinel; candidate diagnostic gap, not established cause.
Only environment_test.go edited: fixed audit-update label and exact known
database-closed/locked/table-locked/bad-connection leaf labels; two unit cases added.
No raw error/SQL/data output, production or cleanup/assertion/timeouts changed.

Same scratch Go1.27.4/offline/readonly-p1/GOMAXPROCS2 environment and3m timeout:
- gofmt -w tests/e2e/cg14/environment_test.go: exit0.
- go test -race -count=1 -v -tags=e2e -timeout=3m ./tests/e2e/cg14
  -run '^TestCG14GatewayCloseCategories$': leaf_unit_exit=0, six cases PASS,
  package1.586s.
- OBOT_CG14_EXECUTE=approved-local go test -race -count=1 -v -tags=e2e
  -timeout=3m ./tests/e2e/cg14 -run
  '^TestCG14CredentialRemovalLifecycle$/^deconfigure$': leaf_deconfigure_exit=0,
  child22.93s/parent24.54s, package26.226s; cleanup/completion observed.

Logs/exits retained at /scratch/cg14-integration/evidence/cg14-leaf-unit.log and
cg14-leaf-deconfigure.log. Error did not recur; underlying cause not classified.
No extra repetition or complete-suite rerun; prior bounded failure and full-suite
FAIL remain valid. PREP27 open. Human maintainability review for over50-line helper
remains required. Static checks follow; authoritative hub tracker untouched.

### 2026-12-17 bounded deconfigure reproduction — FAIL, AI-assisted

User approved at most5 separate race executions, stop first nonzero exit. Preflight
8.9GB scratch free, approximately2.4GiB RAM available/no swap; gofmt/diff checks
passed. Same scratch Go1.27.4/offline/readonly-p1/GOMAXPROCS2 environment; command
per run (no changes between runs):

```bash
OBOT_CG14_EXECUTE=approved-local go test -race -count=1 -v -tags=e2e -timeout=3m ./tests/e2e/cg14 -run '^TestCG14CredentialRemovalLifecycle$/^deconfigure$'
```

| Run | Explicit exit / actual result |
|---|---|
| 1 | 0; PASS package25.793s, child22.59s/parent24.19s |
| 2 | 0; PASS package26.880s, child23.69s/parent25.27s |
| 3 | 0; PASS package27.127s, child23.99s/parent25.51s |
| 4 | 0; PASS package28.953s, child25.78s/parent27.34s |
| 5 | 1; FAIL package25.602s, child24.42s/parent25.01s; gateway shutdown failed categories=[mcp-audit] |

Full five-log classification: zero WARNING: DATA RACE reports, one gateway
shutdown failure (run5). Known SQL/GORM sentinels, numeric Code() driver and deeper
operation categories did not match; absence of those labels does not identify
cause or establish harmlessness. First-failure stop honored, no additional retry.
No source/module/assertion/cleanup/production edits during these runs. Full logs
and explicit .log.exit files:
/scratch/cg14-integration/evidence/cg14-deconfigure-bounded-20261217T132834Z-1.log
through -5.log; prefix.meta records UTC time/source fingerprints/resource checks.
Latest full race verdict remains FAIL235.622s; PREP27 unresolved. Obtain amended
read-only return-path/driver triage and safe leaf classification before repair or
further execution. No raw error/SQL/audit data requested. Hub tracker untouched.
Final static/document validation follows this record update.

### 2026-12-17 underlying MCP-audit diagnostic follow-up — focused PASS

AI-assisted, user-approved read-only triage and test-only diagnostics.
persistMCPAuditLogsContext serializes flushes, detaches buffer, inserts under30s
context, restores failed batch. insertMCPAuditLogs validates source fields then
performs transactional insert/response lookup/update/orphan insert. These paths
can return failures independently of a data race; actual failing cause unknown.
Classifier adds fixed source/insert/orphan/lookup stages, sql.ErrConnDone/ErrTxDone
and GORM sentinel categories, numeric driver Code(). No raw message/SQL/audit data
logged. One database-sentinel unit case added. No production or cleanup edits.

Using same scratch Go1.27.4/offline/GOMAXPROCS2/readonly-p1 environment:

| Command | Actual result |
|---|---|
| gofmt -w tests/e2e/cg14/environment_test.go | Exit0 |
| go test -race -count=1 -v -tags=e2e -timeout=3m ./tests/e2e/cg14 -run '^TestCG14GatewayCloseCategories$' | diagnostic_unit_exit=0, four cases PASS, package1.779s |
| OBOT_CG14_EXECUTE=approved-local go test -race -count=1 -v -tags=e2e -timeout=3m ./tests/e2e/cg14 -run '^TestCG14CredentialRemovalLifecycle$/^deconfigure$' | deconfigure_diagnostic_exit=0; child23.31s/parent24.89s, package26.519s; cleanup/completion observed |

Full logs/exits: /scratch/cg14-integration/evidence/cg14-underlying-diagnostic-unit.log
and cg14-deconfigure-diagnostic.log, adjacent .exit files. Error did not recur;
no underlying cause identified. Passing focused run does not supersede full-suite
FAIL235.622s or resolve PREP27. No additional runtime repetition or production fix
performed. Final formatting/whitespace/document validation follows. Classifier
helper now exceeds50-line guideline; flag for human maintainability review rather
than expand approved diagnostic scope into refactoring. Hub tracker untouched.

### 2026-12-17 full race with safe diagnostics — FAIL, AI-assisted

User approved rerunning full original package selection with diagnostics enabled.
Same scratch Go1.27.4/offline environment, GOMAXPROCS=2, GOFLAGS=-mod=readonly -p=1,
unchanged15m test timeout/60m harness allowance. Preflight11GB scratch free,
approximately2.4GiB RAM available/no swap; formatting/diff whitespace checks PASS.
Exact command:

```bash
OBOT_CG14_EXECUTE=approved-local go test -race -count=1 -v -tags=e2e -timeout=15m ./tests/e2e/cg14
```

Actual explicit cg14_race_exit=1, package235.622s. Full1224-line output retained at
/scratch/cg14-integration/evidence/cg14-race-diagnostic-20261217T130845Z.log;
.log.exit records numeric exit, .meta records time/toolchain/source SHA256/storage.
Full-log classification: zero WARNING: DATA RACE reports. Neither earlier nah nor
remotedialer race class observed; this is not a full acceptance PASS.

- Isolation PASS child29.91s/parent31.61s, explicit cleanup/completion.
- Rotation PASS child35.36s/parent36.94s; observed reconcile317ms/first-new2177ms,
  one attempt, not SLA.
- Deconfigure FAIL child28.09s/parent28.95s; log511 reports gateway shutdown failed:
  categories=[mcp-audit]. Removal aggregate FAIL116.12s. Empty/deletion/revocation
  children PASS29.56s/24.67s/27.34s respectively.
- CG19 PASS child23.13s/parent24.78s; concurrent configuration PASS23.85s/25.43s.
- Diagnostic unit and all receiver/snapshot regressions PASS.

Failure localized to MCP-audit persistence stage; actual underlying driver/error
remains unknown. Cancellation/deadline categories absent, not proof that storage
lifetime is safe. Prior isolation cleanup failure remains historical evidence;
intermittent cleanup now affects another child. No race/other assertion failure
found by full-log classification. Stop at scope boundary: request amended safe
underlying-error diagnostic/triage before edits/retry. No source/module/production
change during this run; no cleanup suppression, timeout extension or audit disabling.
Hub tracker untouched; CG14 incomplete. Final static checks follow records update.

### 2026-12-17 safe cleanup diagnostic amendment — AI-assisted; focused PASS

Approved test-only edit: environment_test.go adds gatewayCloseCategories and
TestCG14GatewayCloseCategories. Gateway cleanup still fails on every nonnil error;
only diagnostic changes. Fixed cancellation/deadline and four source-defined audit
stage labels leave the error chain; no raw error/type/driver/data values logged.
Joined/wrapped errors traversed with32-level bound; unknown errors classified
unclassified. Unit cases cover cancellation/wrapping, joined deadline/stage and
private-message exclusion. No cleanup ordering/timeouts or production changes.

Same scratch/offline environment as previous race run, including Go1.27.4,
GOFLAGS='-mod=readonly -p=1', GOMAXPROCS=2, GOSUMDB=sum.golang.org.

| Command | Actual result |
|---|---|
| gofmt -w tests/e2e/cg14/environment_test.go | Exit0 |
| go test -race -count=1 -v -tags=e2e -timeout=3m ./tests/e2e/cg14 -run '^TestCG14GatewayCloseCategories$' | diagnostic_unit_exit=0; all three cases PASS; package1.639s |
| OBOT_CG14_EXECUTE=approved-local go test -race -count=1 -v -tags=e2e -timeout=3m ./tests/e2e/cg14 -run '^TestCG14SharedCredentialIsolation$' | isolation_diagnostic_exit=0; child27.39s, parent29.00s, package30.654s; cleanup/completion/exit observed |

Logs/exits retained in /scratch/cg14-integration/evidence/cg14-cleanup-diagnostic.log
and cg14-isolation-diagnostic.log, adjacent .exit files. No gateway error recurred;
diagnostic cannot establish its cause from this pass. Prior full-suite cleanup
failure remains valid; latest full race gate FAIL. PREP27 not closed. No fix inferred
from changed timing; no extra repetition/full rerun performed. Human review should
inspect bounded classification and existing lifecycle size-guideline exceptions.
Static formatting/whitespace/document checks follow. Hub tracker untouched.

### 2026-12-17 sandbox race attempt — AI-assisted; harness interruption

**Superseding retry result:** command completed with explicit
`cg14_race_exit=1`, package206.387s. Full output retained at
`/scratch/cg14-integration/evidence/cg14-race-20261217-retry.log`, numeric exit in
`.log.exit`, timestamps/toolchain/source SHA256 and final storage in `.meta`.
Read-only classification of all1160 lines found zero `WARNING: DATA RACE` reports.
Neither previously observed race class recurred in this one execution; no claim
that all races are permanently resolved or full gate passed.

| Case | Actual observed result |
|---|---|
| Isolation | FAIL child29.08s/parent29.77s; log190 environment_test.go:125 gateway shutdown failed; parent propagates child exit1 |
| Rotation retained session | PASS child27.28s/parent28.89s; reconcile199ms, first-new1638ms, one attempt; observation not SLA |
| Removal lifecycle | PASS parent99.37s; deconfigure25.22s, empty25.43s, deletion24.61s, revocation24.11s parent subtests |
| CG19 missing configuration | PASS child20.70s/parent22.24s |
| Concurrent configuration | PASS child23.55s/parent25.24s |
| Receiver snapshot/observations/concurrent recording/invalid input | PASS all displayed cases/subtests |

Passing lifecycle cases retain actual child-completion/cleanup markers; isolation
does not. Generic gateway error does not establish actual cause, severity or
harmlessness. PREP27 freshly reproduced independently of race reports; no other
cleanup failure or assertion failure found by full-log classification. WebSocket
abnormal-close informational messages remain preserved, not suppressed or used
as cause proof. No production/security leak claim established by this output.
Stop at scope boundary and request amended safe diagnostic/cleanup plan before
repair. No additional runtime retry or remaining verification started after FAIL.
No Go/module source changed. Hub owner handoff remains required, no CG14 closure.

User explicitly amended the sandbox restriction for original CG14 race execution
using existing `/scratch` Go1.27.4; no source/assertion edits or tool installation.
Probe:15GB scratch free, approximately2.2GiB RAM available, no swap. Command:

```bash
OBOT_CG14_EXECUTE=approved-local go test -race -count=1 -v -tags=e2e -timeout=15m ./tests/e2e/cg14
```

Environment: PATH selects scratch Go1.27.4; GOTOOLCHAIN=local, GOWORK=off,
GOPROXY=off, GOSUMDB=sum.golang.org, GOFLAGS='-mod=readonly -p=1', GOMAXPROCS=2,
GOMODCACHE=/scratch/go-mod, GOCACHE=/scratch/cg14-build-cache,
GOTMPDIR=TMPDIR=/scratch/cg14-build-tmp. All package cases retained, no suppression.
First start2026-12-17T12:35:29Z; harness background command timeout120s sent SIGTERM,
exit143. Log empty, no numeric Go-test exit or test output; compilation interrupted,
not a test timeout/race/cleanup verdict. Subsequent pgrep found no remaining test/
compiler processes (exit1 no match); scratch13GB free. Initial evidence preserved
at `/scratch/cg14-integration/evidence/cg14-race-20261217T123516Z.log` and `.meta`.

Reported interruption before explicit retry with3600000ms/60m harness allowance;
Go-test15m timeout and exact command/environment unchanged. Separate retry output,
source fingerprints and explicit exit path:
`/scratch/cg14-integration/evidence/cg14-race-20261217-retry.*`.
Outcome pending; PREP25/26 race acceptance and PREP27 cleanup not cleared.

### 2026-12-16 approved immutable integration — AI-assisted; runtime pending

User approved five files only: root go.mod/go.sum and CG14 README/TRACKED-WORK/
VERIFICATION. Confirmed remotedialer implementation adoption. Pre-edit copies are
retained under `/scratch/cg14-integration/pre-edit`; command outputs under
`/scratch/cg14-integration/evidence`. Source baseline remains
`48f6fa27c8f37d8420245de423d85544a2219fbf`; five Go fixture files and generated
certificate evidence untouched. Initial probe `2026-12-16T19:59:09Z`: 17GB scratch
free, approximately2.4GiB RAM available, no swap. After population: 15GB free.

Provenance established using read-only GitHub API/Go proxy metadata:

| Original module | Immutable replacement / origin | Verified checksums |
|---|---|---|
| github.com/obot-platform/nah | github.com/GSA-TTS/mcp-server-hub-nah v0.0.0-20261216195307-f27b0757d54d; PR1 merge f27b0757d54d3118abf36ce3e5fcdc7cd249119a | zip h1:rwSFxanUT70Zg2Ueoz21m+p4wDwifDLI4G89F1DvMGo=; mod h1:TyPf4xvzASVKwM9lsiYt1qtgqLo8WObogq970aGeU+w= |
| github.com/rancher/remotedialer | github.com/mark-aronson/mcp-server-hub-remotedialer v0.0.0-20261216194658-c60070503e96; PR1 implementation c60070503e9665e85352ee4b61210b6d047023fd | zip h1:7/rrN0854kjsKxem/qt1lo86oz/h4R/acxCxL9LdFCo=; mod h1:0+dmsw9TPjcqNUPrgAVFZpvbxy1r/fRaGPpVa84OMjU= |

Both forks retain original module declarations and Apache-2.0 licenses. Targeted
source/module files match local clean checkouts byte-for-byte. Nah merge tree
6d3b4b445f803a2d78f800c3d34d242e902c63e3 matches implementation tree. Remotedialer
implementation tree630ce8de0dd1783d23539caf830718fbcff7cc3f differs from merge
tree8fd587d54a5e96e3851569cc6acf40788f1aa487. Actual remotedialer PR:
https://github.com/mark-aronson/mcp-server-hub-remotedialer/pull/1; merge
041555349e61c2b815807fc6448e709f25cc1f4f contains implementation as parent.
Its broader upstream changes/Go1.27.5/logrus1.10.2 are explicitly not adopted.
GSA-TTS remotedialer lookup returned404; no GSA mirror provenance assumed.

Executed per-command environment (not persisted globally):

```bash
export GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2
export GOMODCACHE=/scratch/go-mod GOCACHE=/scratch/cg14-build-cache GOTMPDIR=/scratch/cg14-build-tmp
GO=/scratch/go-mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-arm64/bin/go
```

| Command / environment | Actual outcome |
|---|---|
| Existing scratch `go version` | Exit0: go1.27.4 linux/arm64; no install |
| `go mod download -json` for both exact fork versions; GOPROXY=https://proxy.golang.org, GOSUMDB=sum.golang.org | Exit0, origin/checksums retained in pinned-download.json; only four go.sum entries added |
| `go list -m -json github.com/obot-platform/nah github.com/rancher/remotedialer`; GOPROXY=off, GOSUMDB=sum.golang.org | Exit0; Replace paths/versions/GoVersion/checksums exactly as above |
| Initial `go list -m -json all` offline | Exit1, module lookup disabled by GOPROXY=off; missing baseline/transitive metadata; integrity not attempted in that failed command |
| Approved `go mod download` online with checksums enabled | Exit0, no output; module files still only six additive lines |
| Repeated `go list -m -json all` offline | Exit1, remaining graph metadata missing; not a runtime/test failure |
| Explicit graph population: `go list -m -json all` online with checksums enabled | Exit0, stderr empty |
| Final `go list -m -json all` offline | Exit0; complete graph retained in module-graph.json |
| `go mod verify` offline | Exit0: all modules verified |

No race/full tests, vet/build or listeners executed in sandbox: AGENTS.md requires
operator-local full/race/build execution. No scanner clearance; installed scanner
tools unavailable at discovery. Module integrity is not SCA. Original documented
race selection remains every test in this package, without -run; raw historical
shell invocation is absent from supplied records. README provides full-output/
explicit-exit operator capture. PREP25/26 acceptance and PREP27 cleanup remain open.

Rollback: reverse only two replacement lines/four checksum entries and this
approved documentation increment against saved pre-edit copies after review;
do not reset/delete unrelated work. Human review required before production.
Hub tracker owner receives status handoff; authoritative dirty tracker untouched.
Final static/source-preservation checks follow this documentation update.

At `2026-12-16T20:03:03Z`, `gofmt -l tests/e2e/cg14` and `git diff --check`
each exited0 without output. Read-only Python validation exited0: all three
documents have required frontmatter, valid related-file links, no trailing
whitespace and preserved historical lines. Five Go-source SHA256 fingerprints
were printed for operator comparison; no Go edits made. Tracked diff remains
two go.mod additions and four go.sum additions; documentation files remain
untracked as before. No new content file introduced. Final whitespace/metadata
validation is repeated after this transcript increment. Runtime checks remain
NOT RUN/operator-local; no race, cleanup, lint, build or security PASS inferred.

### 2026-12-16 timeout/Close regression follow-up — AI-assisted; PASS

User approved test-only plan: `wsconn_test.go` plus these two tracking records.
Added `TestWSConnWriteTimeoutWhileLocked`, `TestWSConnCloseInterruptsRead`,
`TestWSConnCloseWhileWriteLocked`, `TestWSConnControlHandlersAfterClose` (ping/pong),
and a five-second result-wait helper. Real TLS WebSocket pairs reuse the existing
certificate-verifying helper. Tests use mutex/channel synchronization and bounded
waits; no production change, dependency/CI edit, commit, push or deployment.

Timeout test holds the mutex until the caller returns `i/o timeout`, then releases
it and verifies the queued payload arrives and the writer releases the mutex.
This documents current caller-timeout semantics, not queued-write cancellation.
Close tests verify closure independently of the write mutex, error results for
subsequent zero/nonzero-deadline messages and controls, read/Close completion, and
both control-handler errors after closure. The reader-start channel establishes
goroutine entry, not proof of a kernel-blocked read before Close. Closed-handler
tests invoke installed handlers directly; earlier concurrent tests exercise real
wire ping/pong dispatch. No goroutine-count or sleep-based inference used.

Using the scratch-cache offline environment from the following section, observed
through `2026-12-16T19:44:41Z`:

| Command/check | Actual result |
|---|---|
| `gofmt -w wsconn_test.go` | Exit 0, no output |
| Initial `go test -p=1 -count=20 -race -timeout=3m -run '^TestWSConn' .` | Exit 0, root `ok` 3.037s |
| Same focused command after bounding deadline-refresh result wait | Exit 0, root `ok` 3.364s; final test tree |
| `go test -p=1 -count=1 -timeout=5m ./...` | Exit 0, root `ok` 1.278s; other packages no test files |
| `go test -p=1 -cover -count=1 -race -timeout=5m ./...` | Exit 0, root `ok` 3.099s, 65.2% statements; other packages 0.0% |
| `go vet -p=1 ./...` / `go build -p=1 ./...` | Each exit 0, no output |
| `gofmt -l wsconn.go wsconn_test.go` / `git diff --check` | Each exit 0, no output |
| `git diff --exit-code -- go.mod go.sum` | Exit 0, no output; unchanged |

Final documentation metadata/link/whitespace checks follow. Human review should
check bounded cleanup and current timeout semantics before adoption. No security
scanner or original integrated CG14 race pass inferred; those gates remain open.
Rollback: remove only this approved test increment after review, preserving the
preexisting source/test work. Timestamped session tool audit retains edits/commands.

### 2026-12-16 scratch-cache follow-up — AI-assisted; repository checks PASS

User explicitly approved downloading needed modules into `/scratch`. Probe at
`2026-12-16T19:39:59Z` found 19 GB free. Created dedicated module/build caches under
`/scratch/remotedialer-go`; no global configuration or dependency versions changed.
Download used HTTPS Go proxy and enabled checksum database verification:

```bash
mkdir -p /scratch/remotedialer-go/pkg/mod /scratch/remotedialer-go/build-cache
GOTOOLCHAIN=local GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org GOWORK=off GOFLAGS=-mod=readonly GOPATH=/scratch/remotedialer-go GOMODCACHE=/scratch/remotedialer-go/pkg/mod GOCACHE=/scratch/remotedialer-go/build-cache GOMAXPROCS=2 go mod download
```

Both commands exit 0, no output. Subsequent checks used this exact offline prefix
in the remotedialer checkout:

```bash
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly GOPATH=/scratch/remotedialer-go GOMODCACHE=/scratch/remotedialer-go/pkg/mod GOCACHE=/scratch/remotedialer-go/build-cache GOMAXPROCS=2
```

The export above represents the per-command environment actually supplied, not a
persisted shell/global configuration change. Actual results through
`2026-12-16T19:42:07Z`:

| Command | Exit / actual output |
|---|---|
| `go test -p=1 -count=10 -race -timeout=3m -run '^TestWSConnConcurrentControlAndMessageWrites$' .` | 0; root package `ok`, 1.352s; both ping/pong subtests executed across ten runs |
| `go test -p=1 -count=1 -timeout=5m ./...` | 0; root package `ok`, 1.397s; client/dummy/metrics/server have no test files |
| `go test -p=1 -cover -count=1 -race -timeout=5m ./...` | 0; root package `ok`, 3.264s, 64.5% statements; client/dummy/metrics/server 0.0% |
| `go vet -p=1 ./...` | 0; no output |
| `go build -p=1 ./...` | 0; no output |
| `go mod verify` | 0; `all modules verified` |
| `git diff --exit-code -- go.mod go.sum` | 0; no output, module files unchanged |
| `gofmt -l wsconn.go wsconn_test.go` / `git diff --check` | Both 0; no output |
| `du -sh` module/build cache | 54M modules, 325M build cache |

Real test-owned TLS listeners ran successfully, not mocked execution. No Go edits
made. This supersedes the prior missing-module runtime blocker, not the original
CG14 race failures: no Obot integration or original composite-endpoint CG14 rerun
performed. Explicit timeout/Close regression review, human approval and unavailable
security scanners remain open under PREP-25. No installation of scanner tools,
CI edits, commits, pushes or deployment. Final tracking-document metadata/links/
whitespace checks follow; historical results below preserved.

### 2026-12-16 remotedialer-only resume — AI-assisted; runtime BLOCKED

User-approved scoped source/test review and verification, these two tracking
documents, and temporary local TLS listeners. Existing `wsconn.go` and
`wsconn_test.go` modifications preserved without further Go edits. Branch
`cg14-remotedialer-deadline-backport`, HEAD
`1c09457bfdb3bbb87b80a95be4b6c73051d9f2c8`. No nah changes, dependency downloads,
CI edits, commits, pushes, deployment or Obot dependency integration.

Observed in `mcp-server-hub-remotedialer` at `2026-12-16T19:38:20Z`:

| Command/check | Actual result |
|---|---|
| `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go version` | Exit 0: `go version go1.27.3 linux/arm64`; sufficient for module Go 1.24.0 |
| Focused race command below | Exit 1, setup failed before compilation: `module lookup disabled by GOPROXY=off`; required gorilla/websocket, pkg/errors, logrus, testify and prometheus modules absent |
| `gofmt -l wsconn.go wsconn_test.go` | Exit 0, no output: PASS |
| `git diff --check` | Exit 0, no output: PASS |
| Probe golangci-lint, gitleaks, govulncheck, staticcheck, trivy | None available; no installation. Lint/SAST/secrets/SCA scanner gates BLOCKED |

Executed focused command:

```bash
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2 go test -p=1 -count=10 -race -timeout=3m -run '^TestWSConnConcurrentControlAndMessageWrites$' .
```

Go printed downloading intentions, but lookup was disabled: no dependencies fetched
or listeners started. No silent retry. Full suite/vet/build were not attempted
after this prerequisite failure. Pickup commands below are **not observed passes**;
run with an approved prepopulated module cache:

```bash
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2 go test -p=1 -count=1 -timeout=5m ./...
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2 go test -p=1 -cover -count=1 -race -timeout=5m ./...
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2 go vet -p=1 ./...
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2 go build -p=1 ./...
```

CI uses `make test` (`go test -cover ./... -race`); no CI pass inferred. Source
review confirms `refreshWriteDeadline` holds the WriteMessage mutex and leaves
read-deadline updates on the reader path. Existing TLS test trusts the test-server
certificate with TLS >=1.2, tests both control types and zero/nonzero message
deadlines. Explicit timeout/error-path and Close regression gates remain in PREP-25;
successful deadlines and test cleanup are not equivalent coverage. Human review,
immutable integration and original CG14 race rerun remain required; no production
approval or complete remediation claim. Rollback is to decline candidate adoption,
not discard user changes. Timestamped session tools retain the audit trail.

First documentation patch failed context verification and applied nothing because
the nah-only resume had updated these records. Existing nah results preserved;
this additive patch follows. Final documentation metadata/link/whitespace checks
and source formatting/diff checks are repeated after the update.

### 2026-12-16 nah-only resume — AI-assisted; runtime BLOCKED

**Superseding nah results — approved scratch downloads and offline checks:**
User approved missing-module downloads to `/scratch`; probe at
`2026-12-16T19:39:37Z` showed about 20 GB free. In the nah checkout, executed:

```bash
GOTOOLCHAIN=local GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2 GOMODCACHE=/scratch/go-mod go mod download
```

Exit 0, no output. `git diff --exit-code -- go.mod go.sum` exited 0, no output.
Module cache afterwards occupied 1023 MB; about 19 GB scratch space remained.
No dependency-version, toolchain, scanner or CI changes. Subsequent checks used:

```bash
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2
export GOMODCACHE=/scratch/go-mod GOCACHE=/scratch/nah-build-cache GOTMPDIR=/scratch/nah-build-tmp
```

| Executed command | Actual output / exit |
|---|---|
| `go test -p=1 -count=1 -v -timeout=2m ./pkg/router -run '^(TestTrigger|TestHandleTriggerSnapshotBeforeStatusSave)'` | All seven top-level regressions and five matching subtests PASS; router 0.013s; exit 0 |
| `go test -race -p=1 -count=10 -timeout=5m ./pkg/router` | router 1.076s; exit 0 |
| `go test -p=1 -count=1 -timeout=10m ./...` | All tested packages PASS: leader 0.044s, locks 21.905s, router 0.010s, runtime 0.008s; other packages report no test files; exit 0 |
| `go test -race -p=1 -count=1 -timeout=10m ./...` | All tested packages PASS: leader 1.145s, locks 25.270s, router 1.041s, runtime 1.043s; other packages report no test files; exit 0 |
| `go vet -p=1 ./...` | No output; exit 0 |
| `go build -p=1 ./...` | No output; exit 0 |
| `go mod verify` | `all modules verified`; exit 0 |

Sequential checks began `2026-12-16T19:42:19.945050Z`; module verification began
`2026-12-16T19:46:24.494921Z`. Background completion supplied actual output and
explicit exit 0 for each command. Source/tests unchanged throughout. This resolves
the historical missing-module blocker below for nah only. Module integrity is not
vulnerability scanning. Configured lint/security scanners remain unavailable;
human review and approved immutable integration/original CG14 race acceptance
remain pending. No PREP-26 closure or production clearance claimed.
An initial transcript patch failed context verification because intervening entries
had changed the document; nothing applied. This anchored update preserves them.

Approved mode: scoped review/edit of the three existing nah Go changes and these
two PREP-26 records. User explicitly restricted this resume to nah. Nah checkout:
`/Users/marksaronson/Documents/code_projects/mcp-server-hub/mcp-server-hub-nah`,
branch `main`, HEAD `7e7e531adb0924d1954bfd937dd6ac69f371c6b4`.
Existing source/tests were preserved without further Go edits. No commit or push.

Read-only review: `Trigger` is called before `save.save`, whose status update may
mutate the request object. `toObject` already performs `DeepCopyObject` and
preserves nil; enqueue now uses it rather than retaining the request pointer.
The two pending-map assignments are snapshot enqueue and nil deletion. Matching
reads drained snapshots; keys, last-write coalescing and optional `fields.Fields`
behavior remain unchanged. Caller ownership must still exclude mutation during
the synchronous copy itself. Tests exercise the production enqueue/process and
handler/save paths with a controlled queue/status writer; they do not establish
live backend integration or permanent-worker shutdown behavior.

Tool/resource probe at `2026-12-16T19:38:05Z`: `GOTOOLCHAIN=local go version`
reported `go1.27.3 linux/arm64`; nah requires Go 1.26.4. Worktree filesystem had
4.0 GB available; memory 2864 MB available, no swap. `golangci-lint`, `gitleaks`,
`govulncheck` and `gosec` were not found. No installations attempted.

Exact executed focused command (working directory: nah):

```bash
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2 GOCACHE="$PWD/.cg14-build-cache" GOTMPDIR="$PWD/.cg14-build-tmp" go test -p=1 -count=1 -v -timeout=2m ./pkg/router -run '^(TestTrigger|TestHandleTriggerSnapshotBeforeStatusSave)'
```

Observed output included `module lookup disabled by GOPROXY=off` for missing
modules, including `github.com/moby/locker`, Kubernetes and OpenTelemetry modules;
ended `FAIL github.com/obot-platform/nah/pkg/router [setup failed]`, exit **1**.
Go's `downloading` notices did not establish downloads: retrieval was disabled.
Compilation and test execution were not reached. No retry or module-file edit.

| Check | Actual outcome for nah resume |
|---|---|
| `gofmt -l pkg/router/trigger.go pkg/router/trigger_test.go pkg/router/handler_test.go` | PASS, exit 0, no output |
| `git diff --check` | PASS, exit 0, no output; untracked tests separately checked after this record update |
| Focused regressions | BLOCKED, setup exit 1, missing offline modules |
| Race tests / full repository tests | NOT RUN; same missing-module prerequisite |
| Vet / build | NOT RUN; same missing-module prerequisite |
| Configured lint / SAST / secrets / SCA | BLOCKED, scanners unavailable; no security clearance |
| Original CG14 integration race suite | NOT RUN; immutable integration separately gated |

Operator pickup with an already populated module cache (not executed here):

```bash
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2
go test -p=1 -count=1 -v -timeout=2m ./pkg/router -run '^(TestTrigger|TestHandleTriggerSnapshotBeforeStatusSave)'
go test -race -p=1 -count=10 -timeout=5m ./pkg/router
go test -p=1 -count=1 -timeout=10m ./...
go test -race -p=1 -count=1 -timeout=10m ./...
go vet -p=1 ./...
go build -p=1 ./...
make validate
```

Capture actual outputs/exits; stop on failure rather than infer clearance. Do not
use `make setup-ci-env` or `make validate-ci` in this dirty checkout: they can
install tooling or generate/tidy artifacts outside the approved scope. Human
review should focus on custom-object deep-copy correctness and downstream race
acceptance. No new dispatch registration or configuration consumer was introduced.
Rollback, if approved, is removal of the enqueue-copy change and its two new test
files through normal reviewed change control, not deletion of unrelated work.
Security impact: object ownership/data-integrity repair; no auth, network or
credential-handling changes. Source review alone does not approve production use.

- `git worktree add -b test/cg14-shared-credential-lifecycle /Users/marksaronson/Documents/code_projects/mcp-server-hub/obot-cg14-shared-credential-lifecycle 48f6fa27c8f37d8420245de423d85544a2219fbf`: exit 0; new branch/worktree, HEAD reported PR62 merge.
- `gofmt -w` on the five scoped Go files: exit 0, no output; repeated after fixture corrections. Syntax/formatting only, not compilation.
- `gofmt -l tests/e2e/cg14`: exit 0, no output.
- `git diff --check`: exit 0, no output. New files are untracked, so the additional whitespace check below is necessary.
- Read-only Python scope/frontmatter/link/whitespace check: exit 0; exactly eight files, all lines free of trailing whitespace, all three Markdown files contain required frontmatter and valid local related-file links. Output ends `PASS: exactly eight scoped files`.
- Conflict-marker search in `tests/e2e/cg14`: no matches.
- Tool availability probe at `2026-12-16T13:38:27Z`: golangci-lint, gitleaks, govulncheck and Trivy unavailable; no installation attempted.

All edits and checks above occurred on 2026-12-16 in the approved worktree via the
session tool audit trail. No network/service execution or existing-file edits.
Final static checks are repeated after this transcript update.

Review focus: `startEnvironment`, `environmentConfig`, `newFixture` and receiver
dispatch exceed the 50-line engineering guideline; retain explicit setup for this
draft, but human review should require helper splitting within the approved files
before adoption. No size-rule exception or lint pass is inferred. Check startup
failure cleanup, informer convergence, stateless protocol framing, and retained
session behavior in the first real run.

## Blocked / not executed

### 2026-12-16 nah enqueue ownership — aliasing defect confirmed

Operator supplied pinned router/trigger.go and HandlerSet.handle. Trigger stores
`req.Object` directly in toTrigger under the queue lock and starts asynchronous
processing. HandlerSet.handle calls Trigger before save.save; save performs status
Update whose response decoder mutates that same object. Asynchronous matching reads
the pending pointer outside the queue lock. This confirms the enqueue aliasing
mechanism corresponding to observed MCPServer status/matcher races, not merely a
coincidental dependency stack location. Map synchronization does not protect object
mutation after enqueue.

Recommended dependency-owner design: deep-copy nonnil objects at the trigger queue
ownership boundary, preserve nil deletion markers, key/coalescing/selector semantics,
and test mutation-after-enqueue plus race execution. Other retained aliases/cache
stores should be reviewed; a queue copy alone is not asserted to fix every race.
No nah/Obot production/dependency changes authorized or made. Immutable integration,
upstream contribution and downloads remain separate approvals. WebSocket and nah
defects are now independently evidenced; cleanup failure remains a separate cause
investigation. Exact remediation plans belong to owner-coordinated tracks.

### 2026-12-16 pinned-source triage — write synchronization defect confirmed

Operator supplied pinned remotedialer wsconn.go, nah save.go, trigger processing
and cached subresource update excerpts. Read-only findings:

- **Confirmed WebSocket write-side synchronization mismatch:** wsWrapper.WriteMessage
  holds its mutex around conn.WriteMessage; ping handler releases the mutex after
  WriteControl and subsequently calls SetWriteDeadline without it; pong handler
  likewise calls SetWriteDeadline without the write mutex. These exact operations
  match race detector writer/read stacks. Read-deadline operations run on the reader
  path and must not be indiscriminately moved under a write lock. A reviewed fix
  belongs in the dependency owner track: synchronize write-deadline changes with
  message writes, preserve ping/pong behavior, test timeout/Close interactions and
  both composite endpoints, then integrate an approved immutable revision. No
  dependency patch, upgrade, fork, module-cache modification or network action here.
- **Strong nah object-aliasing candidate, enqueue boundary pending:** router.save
  calls Status().Update with req.Object; subresource writer decodes its response
  into that object before cache store. Trigger processing reads pending object
  pointers asynchronously outside the queue lock. The race reports corroborate
  those mutation/read paths. Need Trigger enqueue implementation and handler ordering
  to establish where the mutable object is retained. Candidate ownership fix is
  snapshotting at the correct queue boundary, not global locking of MCPServer.Get
  or speculative changes to generated storage APIs. No fix prescribed as final.

Proposed separate approvals: (A) dependency-owner WebSocket synchronization/review
and immutable integration plan; (B) nah enqueue-ownership triage and separately
reviewed snapshot fix; (C) test-only gateway cleanup diagnostics/order amendment.
These are tracked blocked records, not approved implementation. CG14 stays test-only;
CG28 auth-error work is not modified or duplicated. Affected ordinary tests PASS
does not supersede failing race verification. Preserve full private race logs.

### 2026-12-16 affected-package verification PASS; read-only triage approved

Operator supplied affected-package command results, explicit `affected_tests_exit=0`:
vmcp1.340s, authz1.939s, handlers18.297s, mcpgateway11.445s, oauth5.931s,
mcp6.433s, safehttp0.878s, tunnel5.575s. These are ordinary affected-package passes,
not race coverage or substitute for the failing race gate. Operator approved
read-only triage only; no production/dependency/fixture remediation authorized.

Obot source review finds:

- pkg/tunnel/composite.go hands a raw websocket.Conn to remotedialer client
  sessions at line182, and remotedialer server registration at234. Context-driven
  closure at184 is separate from the race stacks' write-deadline operations.
  Both ends are actual production routing paths, not synthetic direct injection.
  Need pinned wsconn.go to confirm shared lock/deadline ownership before assigning
  a patch; no assumption that Obot-level serialization fixes internal races.
- MCPServer.Get is a simple field read, not an independent mutation. Race writer
  enters nah save/status-response decoding, reader enters nah trigger matching.
  Need pinned save/trigger/cached code to establish reference retention and copy
  boundary. Do not add object-local locks or mutate storage API as a speculative fix.
- Fixture cancels services at environment_test.go before GatewayClient.Close.
  services.New gives storage the same context; GatewayClient.CloseContext flushes
  queued audits and closes its database. Thus early storage cancellation is a
  concrete cleanup-order candidate, independently of race reports/instrumentation
  cost. Actual returned error remains unknown; needs approved secret-free diagnostic
  amendment before any cleanup fix. No audit disabling/timeout extension proposed.

Module source caches supplied by operator are not visible in sandbox. No external
source retrieval, dependency installation or module-cache modification attempted.
Next approved triage: operator-local excerpts of pinned remotedialer/wsconn.go and
nah router/save.go, router/trigger.go, runtime/cached.go. No runtime retry needed
for this step. Human owner should coordinate race findings with hub tracking.

### 2026-12-16 race gate — FAIL, production-path findings; implementation halted

Operator supplied full requested `go test -race` output, package **149.942s**,
explicit `cg14_race_exit=1`. This is not a fixture setup failure or race PASS.
The non-race suite PASS15.743s remains separate evidence, not overall clearance.

At least two distinct race classes are visible (not a claim of exhaustive count):

1. **Composite tunnel WebSocket deadline/write concurrency:** gorilla/websocket
   messageWriter.flushFrame conn.go:630 reads state concurrently with
   Conn.SetWriteDeadline conn.go:797. Callers are rancher/remotedialer wsWrapper
   WriteMessage wsconn.go:50/60 and setupDeadline wsconn.go:91/97. Both registration
   and composite-client paths are visible through Obot pkg/tunnel/composite.go
   ServeCompositeRegistration/serveCompositeConnection. Pinned dependencies:
   remotedialer v0.6.2-0.20260812153830-1c09457bfdb3; gorilla/websocket
   v1.5.4-0.20250319132907-e064f32e3674. Reports occur during calls, not solely cleanup.
2. **Controller shared-object mutation/read concurrency:** controller-runtime
   targetZeroingDecoder/status update mutates MCPServer while nah objectMatcher/
   trigger processing reads MCPServer.Get. Paths include nah router/save.go:36,
   matcher.go:72, trigger.go:167 and Obot storage/apis/obot.obot.ai/v1/mcpserver.go:
   190/196. Pinned nah dceda7103076, controller-runtime v0.24.1. Visible in empty-
   credential, revoke-access and CG19 setup; root ownership/cause needs review.

Several lifecycle children additionally report gateway shutdown failed. Its actual
error is not logged by the current fixture, so cause is unestablished; do not assume
it is the race, instrumentation overhead or harmless cancellation. Rotation under
instrumentation observed107ms reconciliation/1503ms first new generation, one
attempt, but that test FAILs and this is not passing propagation-bound evidence.
Receiver/snapshot tests PASS; all lifecycle parent cases shown FAIL, race findings
and/or explicit cleanup failures preserved. Affected-package output not supplied.

Implementation halted at production/dependency scope boundary. No race suppression,
serialization workaround, test exclusion, dependency upgrade/module-cache edit,
production patch, public security issue or self-clearance. Preserve full operator
race log privately. Potential security impact is not established (no credential
leakage shown); human security review should assess concurrency/data-integrity risks
under SA-11/SI-7. Obtain separately approved read-only triage and owner-coordinated
durable tracking before any remediation; independent CG28 work remains untouched.

### 2026-12-16 corrected full CG14 suite — PASS, exit0

Operator supplied final output for the requested complete selected suite command:
package **15.743s**, explicit `cg14_suite_exit=0`, overall PASS. Concurrent
configuration child PASS1.68s/parent PASS1.76s with verified child assertions,
explicit cleanup and process exit; snapshot-clearing regression and all displayed
receiver tests PASS. Earlier test result lines and current-run rotation timings
were not included in this final excerpt; the successful full-command exit is
evidenced, but omitted individual durations are not invented. Preserve full local
output for human review. The previously observed rotation13ms/104ms belongs only
to its earlier recorded run, not this run or a guaranteed bound.

This supersedes failed full-suite status for the corrected prepared test tree.
No Go source/assertions changed after this result. Documentation-only updates and
static checks follow. Local PASS does not close CG14, establish graceful worker
drain, replicas/FastMCP/deployed-image behavior, security acceptance or personal-key
rollout. Operator-local race/affected integration/lint/build/security checks and
human review remain pending; integration requiring downloads remains gated.

### 2026-12-16 complete full-suite evidence and snapshot correction

Operator supplied the full earlier run (same package166.842s/exit1, not another
execution). Isolation PASS child1.94s/parent2.02s. Rotation PASS child1.75s/parent1.84s:
reconcile_ms=13, first_new_ms=104, attempts=1. This is a single synthetic observed
propagation time, not a bound/SLA or immediate revocation promise. Retained client
session/connection and fresh-session control passed; actual upstream is stateless.
Access revocation PASS child1.59s/parent1.69s with unchanged measured upstream
interval and unaffected B. Removal aggregate FAIL97.19s: deconfigure FAIL31.68s,
empty-credential FAIL31.51s (both required-configuration wait), deletion FAIL32.31s
(connection-deletion wait). CG19 FAIL31.57s at required-configuration wait, before
challenge assertions. Concurrent configuration FAIL31.61s at concurrent-reset
wait; concurrent POSTs succeeded, final generation assertions not reached.

Fixture decode reused a populated struct, retaining Configured=true when omitted
from JSON (status uses omitempty). Correct request helper to decode a fresh whole
snapshot; add no-listener regression for clearing omitted bool/slice values.
Do not weaken required-configuration predicates. Deletion now verifies storage
NotFound directly (not accepting a403 as deletion evidence), then separately
checks API denial. Existing stale-key/no-upstream and unaffected-user assertions
remain. Source authz maps missing resources to denial; old API404-only wait did
not establish resource persistence. No production gap or stale forwarding is
proven by these transition-wait failures. Rerun focused unit/affected lifecycle
cases after correction; prior passes apply to their recorded tree.

### 2026-12-16 full prepared CG14 suite — FAIL; excerpt incomplete

Operator supplied final suite excerpt: TestCG14ConcurrentConfiguration child FAIL
**31.50s**, parent FAIL **31.61s**, propagated `isolated child failed: exit status 1`.
Receiver tests PASS in this run. Package **166.842s**, explicit `cg14_suite_exit=1`.
The actual concurrent-configuration assertion/error and earlier lifecycle results
are omitted; no cause, rotation/removal/CG19 verdict or complete passing subset is
inferred. Prior focused isolation PASS remains separate. Request the preceding
child failure line and all top-level/subtest result lines; if unavailable, run only
the failing concurrent case operator-local with approved service scope/downloads
disabled and retain complete local output. No source/assertion changes justified
by this excerpt. Full-suite/race/lint/build/security/live acceptance remains open.

### 2026-12-16 corrected focused isolation — PASS, exit0

Operator supplied final focused output: child PASS **1.92s**, parent PASS **2.01s**,
package **4.650s**, explicit `isolation_exit=0`. Parent reports child assertions/
explicit cleanup passed and process exited, excluding nil-election graceful drain.
Assertions cover two distinct users/connections, one shared component, distinct
matching credentials, four paired upstream-overlap rounds, wrong-owner read/
configure/delete/connect denial without upstream execution, and shared-spec user
credential exclusion. Administrator fallback-canary setup call passes; no-fallback
after removal remains pending. This supersedes earlier focused failures as current
isolation outcome, without erasing their evidence or establishing CG14 completion.

No Go source/assertions changed after PASS. Documentation-only update and static
checks follow. Next: complete prepared CG14 suite operator-local; stop and preserve
any failing lifecycle evidence, without expanding into production code. A first
multi-file transcript patch had a context mismatch and applied nothing; corrected
patch follows. Race/affected integration/lint/build/security/human review remain.

### 2026-12-16 corrected receiver PASS; isolated setup reaches connection denial

Operator supplied exact focused commands and explicit exits. Receiver tests PASS,
package **3.324s**, `receiver_exit=0`. Isolation child created users, catalog and
vMCP, then returned `endpoint=connection-create POST403 categories=[access denied]`,
body_bytes=35. Child test **0.86s**, parent **0.95s**, package **3.454s**,
`isolation_exit=1`; parent propagated `isolated child failed: exit status 1`.
No timeout/explicit cleanup failure appeared in this run, but no completion marker
or successful lifecycle assertion is established. Cancellation-related storage
warnings remain in supplied output, not suppressed. Earlier index1 timeout did
not recur under subprocess containment; graceful worker drain remains unproven.

Fixture source creates the administrator canary connection before participant
connections, but its profile granted only A/B. VMCPInstanceHandler.Create checks
UserCanReadVMCP, which uses profiles rather than implicit management rights.
Add a separate profile for the exact synthetic owner identity, keeping A/B profile
separate so revocation tests still remove A without granting wildcard access.
No production authorization bypass or credential assertion change. Rerun focused
isolation after this fixture correction; receiver PASS pertains to pre-correction
tree. Formatting/static checks repeated.

### 2026-12-16 corrected-tree receiver rerun — PASS output; exit not supplied

Operator supplied corrected-tree focused receiver output: all three top-level
receiver tests and four observation subtests PASS; package **3.324s**. This confirms
compilation after the Manifest.Config correction and selected receiver behavior.
No numeric exit status was supplied in this message (the printf command text alone
does not establish an exit). No isolation test or child-process output is present.
Request isolated-case output/exit separately; do not infer lifecycle or subprocess
cleanup acceptance from receiver tests. Race/lint/build/security gates unchanged.

### 2026-12-16 post-subprocess compilation — FAIL; field access corrected

Operator reports both focused receiver and isolation commands failed compilation:
`fixtures_test.go:127:15: entry.Config undefined` on MCPServerCatalogEntry.
Explicit `receiver_exit=1` and `isolation_exit=1`; no tests/processes/listeners
reached. This is an AI-generated fixture error, not production lifecycle evidence.
Source type declares a named Manifest field, so the declaration assertion now uses
`entry.Manifest.Config`. Same assertion retained; no module/production change.
Final-tree compilation/runtime remains pending operator-local rerun. Formatting
and static checks repeated after the correction.

### 2026-12-16 approved subprocess amendment — implemented, rerun pending

Operator explicitly approved dedicated already-compiled test-binary subprocesses
as the cleanup boundary. Added exact test/subtest selection, parent timeout (2m),
child Go test timeout (110s), bounded pipe wait, and exit-status/completion-marker
verification. Marker runs after all child cleanups and is withheld on failure.
Lifecycle/removal cases use this boundary; receiver unit tests remain in-process.
Only the unsupported every-replica Stopped wait is replaced. HTTP, session,
leader-controller, gateway and telemetry error checks remain intact. Services
context cancellation remains mandatory. No production/dependency changes.

Subprocess exit proves containment, not graceful nil-election worker drain or
restart safety. Actual child execution has not run in sandbox (Go1.27.3 remains
too old). Operator-local focused revalidation required; no PASS inferred. Final
formatting, source-scope/metadata and whitespace checks rerun after this amendment.

### 2026-12-16 nil-election completion limitation confirmed from pinned source

Operator supplied ElectionConfig.Run and Router.startHandlers source at pinned
nah revision dceda7103076. Nil ElectionConfig.Run returns onLeader(ctx) directly,
without calling signalDone. Router.startHandlers allocates signalStopped; only
Router.done closes it. Thus the every-replica nil-election router's Stopped channel
is not a valid shutdown-completion signal. This explains the repeated index1
timeout, but does not establish termination/drain of its workers or make prior
cleanup runs passing. No dependency or production source edit made.

Amended cleanup approval required: replace the unsupported channel assertion with
an observable supported cleanup boundary, not merely remove it. Candidate is
test-local file election for the every-replica router if supported by its public
API (separate lock, preserve every-replica operation); alternatively a reviewed
process-isolated fixture with bounded process exit. Investigate exact API/worker
lifecycle before implementation. Existing index1 assertion remains until approval;
uppercase header correction has not been runtime verified.

### 2026-12-16 pinned nah shutdown source supplied — investigation pending

Operator supplied read-only source excerpts for pinned nah revision
`dceda7103076`. HandlerSet.Start watches registered GVKs then starts its backend.
Router.Start delegates to electionConfig.Run with r.done as the completion callback.
Router.Stopped returns an already-closed channel only before signalStopped exists;
otherwise it returns that signal. Router.done closes signalStopped. This does not
yet establish whether the nil-election branch invokes the completion callback or
whether backend draining has completed when it does. Obot's every-replica router
has nil election configuration; request the pinned ElectionConfig.Run nil branch
and Router.startHandlers implementation before further cleanup changes.

No runtime command, dependency edit/download, assertion removal or production
patch made from this source excerpt. Uppercase configuration-key correction still
needs focused operator revalidation; existing router-index1 failures remain open.

### 2026-12-16 fourth focused isolation run — validation cause identified

Operator output: vMCP-create400, categories `[invalid VMCP manifest required
configuration cannot be prohibited]`, body_bytes=108. Test **30.93s**, package
**33.773s**, explicit `isolation_exit=1`. Cleanup still times out router_index=1.
No isolation assertions reached. Operator's pinned nah module directory is supplied
but not accessible in the sandbox; attempted read returned file-not-found. No
module-cache downloads or edits attempted.

`pkg/mcpcatalog/validation.go:normalizeConfig` uppercases header keys while
`apiclient/types/vmcp.go:Validate` compares configuration-policy keys exactly.
Fixture used mixed-case key for its vMCP policy; normalized catalog snapshot uses
uppercase. Change synthetic key to uppercase across receiver/declaration/policy/
configuration and assert returned catalog key matches. HTTP matching remains
case-insensitive; required/sensitive/userAllowed assertions unchanged. This is
fixture repair, not production normalization remediation or acceptance evidence.

Await operator-local read-only pinned nah Start/Stopped snippets for cleanup before
further runtime retry; no speculative shutdown change. Static formatting/checks rerun.

### 2026-12-16 third focused isolation run — FAIL, unresolved vMCP setup/cleanup

Operator reports catalog entry creation succeeded (manifest hash update observed),
then `endpoint=vmcp-create method=POST status=400`. Test **30.83s**, package
**33.541s**, explicit `isolation_exit=1`. No connection/configuration or isolation
acceptance is established. Every-replica shutdown still timed out at router_index=1;
LLM/telemetry cleanup errors did not appear in this excerpt, but overall cleanup
is not PASS. Earlier cancellation-order correction is therefore insufficient.

Added only allowlisted source-defined validation fragments and response byte count
to failure diagnostics. No response body, dynamic error argument, credential, URL
or user identity is printed. Await this diagnostic plus inspection of installed
nah router shutdown semantics before further fixes; no production changes or
weakened timeout assertions. Prior source-derived fixture corrections remain
recorded separately from this unresolved failure. Static checks rerun.

### 2026-12-16 focused isolation rerun — FAIL; second fixture correction

Operator supplied `TestCG14SharedCredentialIsolation` output: both synthetic local
users were created and logged in, superseding the initial user-domain setup failure.
A later POST returned 400 (`endpoint=resource`). Test duration **30.99s**, package
**33.466s**, explicit `isolation_exit=1`. No credential-isolation assertions reached.
Cleanup identifies timeout at **router_index=1** plus LLM/telemetry errors. No
fresh receiver output supplied for this iteration; prior receiver passes retained
with their original tree scope. Generated certificates appear in relative paths;
their absolute placement is not proven by this excerpt alone.

Read-only source establishes two further fixture defects:

- `apiclient/types/mcpserver.go:ValidateConfig` rejects UserAllowed on catalog entry
  fields. Remove that flag only from the catalog declaration, retaining the
  required/sensitive header and the existing vMCP component userAllowed policy.
- `services.New` owns every-replica router lifetime. The fixture waited for it
  before canceling services; reorder cancellation after leader drain but before
  every-replica wait. Keep both timeout assertions and give subsequent cleanup a
  separate bounded deadline, rather than an already-expired controller deadline.

Both corrections are test-only and require operator-local rerun. Add safe endpoint
labels for catalog/vMCP/connection creation; response bodies remain unlogged. No
production authentication/gateway/module/CI changes. Formatting/static checks rerun.

### 2026-12-16 operator-local first execution and fixture corrections

Operator reports `go version go1.27.5 darwin/arm64`. The supplied focused receiver
command output shows all three top-level receiver tests PASS, including matching,
missing, unknown and duplicate marker cases, concurrent recording and invalid
input rejection. Package duration **2.682s**, explicit `receiver_exit=0`.
This establishes compilation of the e2e package and receiver logic on that platform,
not lifecycle acceptance or race-detector coverage.

The supplied lifecycle command exited **1**, package **247.791s**. All five
top-level lifecycle tests (including four removal subtests) failed during fixture
setup with `API request failed: method=POST status=400`; none reached credential
routing assertions. Each startup reached SQLite migrations, local auth owner
activation/login and controller lease acquisition. Cleanup then reported controller
shutdown timeout (approximately 30 seconds) and telemetry/LLM shutdown errors.
Receiver tests passed again in that failing suite; the suite is not PASS.
Preserve original operator output locally; private temporary paths and stack traces
are not recopied into this record. macOS /proc and logger initialization warnings,
unencrypted synthetic-storage and absent model-price warnings are not suppressed
or accepted as unrelated without further runtime review.

Source evidence: `pkg/localauth/users.go` initial-owner setup records the owner's
email domain as the provider allowlist; `CreateUser` rejects other domains.
The draft used `example.invalid` while its synthetic owner is `e2e.example.com`.
Scoped fixture correction derives the domain from the existing synthetic owner;
no production/auth implementation or provider allowlist changed. API diagnostics
now identify local-user creation without logging response bodies or input values.

Cleanup hypothesis: canceling the single services/controller context shuts storage
before controllers drain. Scoped fixture correction separates service lifetime from
controller lifetime, mirroring `pkg/server/server.go`; service cancellation remains
mandatory after shutdown, and existing timeout/error assertions remain enabled.
Timeout diagnostics identify the router index. No fabricated cleanup pass claimed.

Post-correction static scope check initially exited 1 because operator execution
generated `apiserver.local.config/` alongside the eight source files. Its contents
were not read, printed, removed or included in the submission. Fixture now uses
`t.Chdir` to confine relative storage-server certificate output to its disposable
directory. Static source scope is checked as eight regular files, preserving that
generated evidence directory. Formatting/metadata/whitespace checks are rerun.

**Post-correction revalidation pending:** first rerun receiver tests and exactly
`TestCG14SharedCredentialIsolation` operator-local; do not rerun all lifecycle cases
until setup and cleanup pass. No production gap is established by these setup errors.
All prior receiver PASS results apply to the pre-correction tree, not final-tree
verification. Formatting/static checks are repeated after correction.

### 2026-12-16 next-gate attempt

Operator approved proceeding with disposable local listeners/services and test-owned
cleanup. This does not authorize installation, external requests or deployment.
OpenCode AI agent first performed a read-only resource/toolchain probe at
`2026-12-16T15:22:44Z`: 3931 MB RAM, 2700 MB available, no swap, 495 MB available
temporary storage, 4.0 GB available worktree filesystem. Installed toolchain reports
`go version go1.27.3 linux/arm64`; all probes exited 0.

Exact bounded focused command:

```bash
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off GOFLAGS=-mod=readonly GOMAXPROCS=2 go test -p=1 -count=1 -v -tags=e2e -timeout=2m ./tests/e2e/cg14 -run '^TestCG14Receiver'
```

Actual output:

```text
go: go.mod requires go >= 1.27.4 (running go 1.27.3; GOTOOLCHAIN=local)
```

Exit **1**, BLOCKED before compilation/test execution. No dependencies downloaded,
module files changed, listener/service started or runtime evidence generated. No
silent retry, toolchain installation or lowered Go requirement. Operator-local
execution with installed Go >=1.27.4 is the next pickup trigger. Full suites/race/
builds remain operator-local. Static checks are repeated after recording this result.

| Check | Actual outcome |
|---|---|
| Focused receiver unit tests | Operator-local PASS, exit 0, pre-correction tree; final-tree rerun pending. Sandbox toolchain remains blocked |
| Focused isolation/concurrent calls | Corrected operator-local PASS, exit0, package4.650s; child completion/exit verified |
| Remaining lifecycle/configuration tests | Corrected full selected CG14 suite PASS, exit0, package15.743s; full local log retained by operator |
| Race tests | NOT RUN: operator-local requirement |
| Relevant package and existing integration tests | NOT RUN: operator-local; existing integration additionally needs Docker/NPX approval |
| Full unit suite/build | NOT RUN: operator-local requirement |
| Lint/SAST | BLOCKED on approved installed tooling/execution |
| Secrets/SCA | BLOCKED on scanner availability/database approval; no clearance claimed |
| Image/live verification | BLOCKED on existing CG12/CG11/CG13/image gates |

Operator-local source compilation and receiver passes are established before the
fixture corrections. Final-tree revalidation is pending. No credential-isolation, session lifecycle,
FastMCP, TLS, replica, audit export or live acceptance pass is claimed. Capture
each real result/exit status and source revision here after approved execution.
