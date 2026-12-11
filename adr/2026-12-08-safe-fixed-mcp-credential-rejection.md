---
title: "Use non-OAuth errors for plain upstream MCP rejection"
description: "CG-28 safe rejection classification and gateway response contract"
status: draft
decision_status: proposed
tier: 2
date: "2026-12-08"
last_updated: "2026-12-08"
decision_makers: ["Requesting operator", "Human implementation reviewer pending"]
category: "Input Validation and Output Handling"
nist_controls: ["SI-10", "SI-15", "IA-5", "AU-3", "SA-11"]
impact_level: pending-human-confirmation
ato_relevance: pending-human-confirmation
risk_treatment: mitigate
related_files:
  - "../pkg/mcp/upstream_rejection.go"
  - "../pkg/mcp/oauth.go"
  - "../pkg/api/handlers/mcpgateway/upstream_rejection.go"
---

# 2026-12-08: Use non-OAuth errors for plain upstream MCP rejection

- **Status:** Proposed; scoped implementation approved, verification/review pending
- **Date:** 2026-12-08
- **Supersedes:** None
- **Superseded by:** None

## Related issues

Hub durable tracker CG-28; CG-12 synthetic rejection acceptance. CG-27 CI cleanup
remains separate. No remote issue or PR was created by this implementation.

## Related ODPs

None identified. This is a fork-local error-handling extension, not approval of
the shared-service authentication architecture or an upstream design proposal.
Any upstream design/submission requires separate review and authorization.

## Context

The CG-12 receiver rejected a wrong fixed gateway marker, but external vMCP
initialization and OAuth URL lookup returned 500. Obot started metadata discovery
on plain 403 and obscured its cause. The embedded composite also returned 500.
Plain rejection cannot establish which credential or policy caused denial.

## Decision

Use the mmmcp fork's separate `component.HTTPError` for plain 403 and preserve
ancestry through OAuth checks. Do not initiate OAuth discovery for plain 403.
Preserve existing 401 behavior and genuine Bearer insufficient_scope 403 flows.

Opt into request-time composite discovery error handling: return constant safe
502 text with no user challenge or upstream diagnostics. Apply the same response
contract to OAuth URL lookup and external initialization. Internal component
initialization retains sanitized 403 so mmmcp can classify the original rejection.
Do not rewrite later tool calls, committed streams or unrelated transport errors.

Derive internal fixed-header provenance during configuration resolution, not from
credential strings. When fixed headers are resolved and no user headers are
configured, suggest administrator review of access and fixed configuration without
claiming a key is invalid. Unknown/mixed ownership and composite discovery get
neutral guidance. The latter uses no display-name-based ownership inference.

## Rationale

Changing `%v` to `%w` alone cannot recover a rejection already obscured by OAuth
discovery. A blanket OAuth challenge is misleading; response-body matching is
unsafe. A default-changing dependency upgrade would broaden unrelated behavior.
The operator instead explicitly selected fork main
`f2e7dbd6cb3f3fdb891a4a90e4c59972946a415c` as the implementation baseline.
It includes newer runtime/notification/storage changes requiring compatibility
verification; the upstream pin alone does not fix CG-28.

## Consequences

No authentication bypass, new credential store, persisted schema, TLS relaxation,
private-address exception, dependency edit or CI change. HTTP responses discard
upstream diagnostic bodies/headers. DNS/TLS/timeouts retain their existing paths.
The generic callback does not cover startup or later tool resolution failures.
Compiler cancellation may select a non-OAuth cause without sibling challenges;
the patch does not change that compiler policy.

Go verification is operator-local. The routing test covers real HTTP stages with
system-server fixtures, not full vMCP owner/JWT/lifecycle routing. Human review,
CI and authorized synthetic live negative/restore acceptance are still required.
The operator confirmed human fork review and separately approved dependency
resolution after fork PR #1 merged. Obot now replaces the upstream module with
`github.com/GSA-TTS/mcp-server-hub-mmmcp v0.0.0-20261208140958-1fbd1ffca4d4`,
resolving immutable merge commit `1fbd1ffca4d44103499b63e6f9fe1610f56d8be4`.
Upstream imports remain unchanged. Resolution added only the replacement and two
checksum entries; no transitive versions changed. Obot verification is still
pending, and dependency presence is not a verified build or live acceptance.

Rollback is the scoped source/dependency reversal after separate approval; no
credential or production resource change is required. Complete CG-12 contract,
redaction and lifecycle acceptance remain pending.

## References

- Hub `cloudgov/TRACKED-WORK.md`, CG-28 and CG-12
- mmmcp fork `docs/decisions/0001-safe-upstream-http-rejections.md`
- Upstream Obot #8688: immutable pseudo-version ending `f2e7dbd6cb3f`

OpenCode AI agent authored this draft; human review is required before deployment.
