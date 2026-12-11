---
title: "Evaluate Bifrost upgrade using previous configuration payloads"
description: "Isolated compatibility experiment; no production upgrade decision"
status: draft
decision_status: proposed
tier: 2
date: "2026-12-08"
nist_controls: ["CM-3", "SA-11", "SI-10", "SR-3"]
impact_level: "pending human confirmation"
ato_relevance: "pending human confirmation"
risk_treatment: mitigate
related_files: ["2026-11-03-resource-backed-llm-configuration.md", "../pkg/llmcore/client/upgrade_compatibility_test.go"]
---

# Evaluate Bifrost upgrade using previous configuration payloads

## Context and problem statement

Obot persists Bifrost-shaped provider/key aggregates, routing rules and global
settings. Newer dependencies change JSON interpretation and raw guardrail APIs.
Compilation does not establish that previous stored data survives edits.

## Decision drivers

- Prevent silent loss of stored credentials, routing fields and settings.
- Preserve the current resource storage and encryption model.
- Avoid a production upgrade without origin confinement and guardrail acceptance.

## Considered options

1. Retain scoped security backports.
2. Evaluate released Bifrost modules plus explicit security remediation.
3. Adopt current development modules, with a larger compatibility surface.

## Proposed outcome

The reviewed experiment now adopts the published core submodule through
`github.com/maximhq/bifrost/core => github.com/GSA-TTS/mcp-server-hub-bifrost/core
v0.0.0-20261211162425-2876ed11563b`. Go resolution confirms repository commit
`2876ed11563bb47c31365f6783d5326956ff9a84` and subdirectory `core`.
Human review was reported complete and reproduced standalone baseline lint
findings accepted by the operator as upstream debt. Reviewer identity was not
provided; no independent review identity is invented here. Normal-module
verification and versioned binary/SBOM refresh are still required after adoption.

Evaluate option 2 in a disposable worktree only. Validate hand-authored synthetic
fixtures against old pinned dependencies first, then run the same real SQLite
resource API load/edit/save/reload test against candidate dependencies. Preserve
every fixture field except deliberate edits; candidate-added defaults are not
automatically approved simply because the field-subset comparison permits them.
Stop on incompatibility and propose an explicit adapter/migration separately.

## Consequences and verification

The candidate post-hook recovery behavior failed existing native policy panic
tests by returning original output. The approved experimental core opt-in now
fails closed on a typed recovered post-hook panic; native ChatCompletion enables
it and retains deferred child-context cancellation. The original message-policy
test remains unchanged. Reverification is pending; optional HTTP/plugin behavior
is not globally changed and this is not an all-streams protection claim.

The candidate scan reported GO-2026-7051 (symbol-reachable IDNA CPU) and
GO-2026-7052 (imported-package trailer CPU) in x/net v0.62.0. The approved
experiment-only update selects x/net v0.64.0 and its required x/crypto v0.60.0,
x/sys v0.50.0, x/term v0.48.0 and x/text v0.44.0. Downloads, graph review,
safehttp/consumer race tests, build and repeated scans remain pending for this
updated selection. No vulnerability clearance or production adoption is implied.

No production adoption is decided. Fixture provenance, old/candidate tests,
complete runtime configuration semantics, encryption coverage, vulnerability
scans and independent human review remain required. SQLite resource API is real;
the plaintext codec is test-only, not production encryption acceptance. Synthetic
fixtures do not represent all production payloads. Global proxy decoding and
routing enabled/scope checks are not live proxy/routing acceptance.

Old-pinned and candidate test execution is pending. Original snapshots and
backports remain intact. Do not rollback by discarding unrelated user changes.
Decision makers and federal applicability must be confirmed before acceptance.
OpenCode AI agent authored this proposed assessment record.
