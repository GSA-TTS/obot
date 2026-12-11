---
title: "Pin patched compression libraries without upgrading Bifrost"
description: "Scoped compression security increment blocking CG-28 image acceptance"
status: draft
decision_status: proposed
tier: 2
date: "2026-12-08"
last_updated: "2026-12-08"
decision_makers: ["Requesting operator", "Independent security reviewer pending"]
nist_controls: ["SI-2", "SA-11", "SR-3", "SI-10"]
impact_level: pending-human-confirmation
ato_relevance: pending-human-confirmation
risk_treatment: mitigate
related_files:
  - "../go.mod"
  - "../apiclient/go.mod"
  - "../pkg/api/handlers/mcpgateway/compression_security_test.go"
---

# 2026-12-08: Pin patched compression libraries without upgrading Bifrost

- **Status:** Proposed; implementation scope approved, verification pending
- **Supersedes / Superseded by:** None

## Context and related work

CG-28's Obot source scan reported symbol-reachable GO-2026-6888 in Brotli
v1.2.2 and GO-2026-6865 in Compress v1.20.0. These pins predate CG-28 and
are also required by the pinned Bifrost modules. The independent apiclient
module uses Compress v1.18.7; root resolution alone does not update its builds.
Other MCP/etcd findings remain separately tracked in hub CG-28.
Related ODP: none identified for this patch-level dependency increment.

## Decision and rationale

Pin github.com/andybalholm/brotli v1.2.7 in root and
github.com/klauspost/compress v1.20.2 in root and apiclient. These are the
operator scanner's reported fixed versions, not an assertion of all-CVE clearance.
Use Go proxy/checksum verification. Preserve Bifrost, MCP, etcd, mmmcp fork
replacement and scanner exception configuration. No blanket tidy or module
boundary change. Root Brotli requirement remains indirect for production use.

Rejected alternatives: a broad latest Bifrost upgrade adds persisted-JSON/API
compatibility risk and does not inherit its upstream dependency replacements;
scanner suppression does not remediate reachable compression flaws. A root-only
Compress update leaves the standalone API client on its independent old pin.

## Compatibility, testing and consequences

Brotli v1.2.7 (commit 33c2a9884269798192b5ecf171288f98939dbe42) requires
Go1.22 and includes MIT notice. Compress v1.20.2 (commit
7f5d8528720c895a6106f201719f87eb030a565d) requires Go1.25, includes BSD-style
primary license and additional Apache/MIT subtree notices. Preserve attribution
in release artifacts. Neither exceeds Obot's Go1.27.4 requirement.

Upstream changes include decoding validation, error handling, encoder changes
and ARM64/AMD64 assembly; compile/tests on one architecture are not sufficient
for cloud.gov Linux AMD64 acceptance. No Bifrost JSON type/default changes are
introduced intentionally; validate existing persistence tests without upgrading
Bifrost. No stored configuration migration is proposed.

Gateway wire decoding remains gzip-only. New tests exercise already-decoded
Brotli/zstd readers through generic audit/hook SSE body interfaces and assert
malformed input errors plus rejection of unsupported wire encodings. They are
compatibility/error-path tests, not exact upstream CVE reproductions. Existing
API tests cover zstd decoded-size limits; root and apiclient suites cover shared
consumers. Run affected/full/race/lint/build and source vulnerability scans
operator-local, retain actual results, and require CI/human security review.

Rollback is separately approved restoration of pins/checksums through a PR;
that would reintroduce reported vulnerable versions and is not safe release
clearance. No production data changes or deployment authorized. MCP/etcd
findings still block publication even after this increment passes.

AI assistance: OpenCode AI agent authored this draft and scoped dependency/tests.
Human review and final-image acceptance remain required.
