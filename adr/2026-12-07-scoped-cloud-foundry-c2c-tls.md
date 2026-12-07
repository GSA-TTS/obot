---
title: "Scope platform TLS trust to the synthetic Cloud Foundry MCP destination"
description: "Implementation draft for CG-12 verified internal TLS without global trust widening"
status: draft
tier: 2
last_updated: "2026-12-07"
nist_controls: ["SC-8", "AC-6", "SA-11"]
---

# Scoped Cloud Foundry C2C TLS

Implementation draft; not shipped or production-approved. Operator approved
GSA-local scoped design and implementation; no upstream ODP acceptance claimed.
Related local tracking: mcp-server-hub/cloudgov/TRACKED-WORK.md, CG-12.

## Context

The synthetic C2C HTTPS health probe passed only after loading platform-provided
CA files in addition to default roots. The existing backend does not permit
61443. Global trust or private-address relaxation would affect external servers.

## Decision

Add only cg12-test-receiver.apps.internal:61443 to the backend exception.
For that HTTPS destination, load system roots plus platform-provided .crt files
and select the augmented transport per request, including redirect targets.
External destinations retain default trust. Keep credential confinement and
header-free OAuth discovery. No mTLS or production gateway authentication claim.

## Consequences and verification

Missing/invalid platform CA inputs fail the approved client's construction.
Existing external clients and HTTP internal listeners do not load platform roots.
Unit, lint, build, security and live MCP acceptance remain required; implementation
is AI-assisted and needs human review. Future real-service destinations require
separate approval rather than inheriting this synthetic exception.

## Rollback

Return to a separately approved prior test image; preserve credential data.
Fixture cleanup and production deployment are separately authorized operations.
