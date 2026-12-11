---
title: "Pin matching patched etcd client modules"
description: "Address the imported etcd TLS handshake advisory without storage redesign"
status: draft
decision_status: proposed
tier: 2
date: "2026-12-08"
last_updated: "2026-12-08"
decision_makers: ["Requesting operator", "Independent security reviewer pending"]
nist_controls: ["SI-2", "SA-11", "SR-3"]
impact_level: pending-human-confirmation
ato_relevance: pending-human-confirmation
risk_treatment: mitigate
related_files: ["../go.mod", "../go.sum", "../pkg/storage/server.go"]
---

# 2026-12-08: Pin matching patched etcd client modules

- **Status:** Proposed; scoped implementation approved, verification pending
- **Supersedes / Superseded by:** None

## Context and related work

During CG-28 security verification, govulncheck reported GO-2026-6107 in
go.etcd.io/etcd/client/pkg/v3 v3.6.13: unbounded TLS handshake goroutines.
The scan classified it as an imported-package finding without a symbol trace.
That does not establish a reachable exploit or prove non-applicability.
These are transitive Kubernetes-related dependencies, not Obot's PostgreSQL
storage backend or a newly introduced etcd database. Hub CG-28 tracks evidence.
Related ODP: none identified for this patch-only dependency update.

## Decision and rationale

Pin api/v3, client/pkg/v3 and client/v3 to matching v3.6.14 releases. client/v3
declares the matching API and package dependencies; avoid unnecessary version
skew. Use approved Go proxy downloads and checksum verification. Preserve the
mmmcp replacement, compression updates, Bifrost/MCP versions and existing
scanner exception scope. Do not run blanket tidy or redesign storage.

Upstream fix 89ff6d50796049d4f1136915ba21504b76e7e372 sets a ten-second
deadline before TLS handshake and clears it after success. The patch releases
require Go1.25, within Obot's Go1.27.4 requirement. Dependency patch availability
is not itself a verified security verdict; repeat source/image scans.

Rejected alternatives: suppressing a package finding without runtime evidence;
updating only client/pkg while leaving the related client/API pins inconsistent;
or broadly upgrading Kubernetes for a dependency-level fix.

## Consequences and verification

No etcd service deployment, datastore change, TLS bypass, auth flow change or
persisted schema migration. Existing shared dependency pins are newer than the
candidate's declared minimums; inspect resolved module graph for unexpected
changes. Verify storage/CLI consumers, affected/full/race tests, pinned lint,
production build/dependency guard and govulncheck. Linux CI remains required.
Existing MIT/Apache/BSD-style dependency notices must remain with artifacts;
this record does not replace license review or final image scanning.

Rollback requires separately approved pin/checksum reversal and would restore
the reported vulnerable dependency; not a security-clearance strategy.
MCP redirect/SSRF remains an independent publication blocker. No commit,
image publication or deployment is authorized by this implementation approval.

AI assistance: OpenCode AI agent authored dependency change and proposed record.
Human review and final verification remain required.
