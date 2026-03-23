# BHIV Sovereign Blockchain — Anchoring Bridge
## L1/L2 Deterministic Anchoring Pipeline

This repository contains the complete off-chain anchoring bridge that allows L2 application chains to commit state roots to the BHIV L1 sovereign truth spine.

---

## What This System Does

```
Artifact → Hash → Anchor → Verify → Trace
```

An L2 application chain produces a state root artifact. That artifact is hashed deterministically, submitted to the L1 anchor contract, and verified for integrity and lineage continuity.

---

## Repository Structure

```
root/
  contracts/          — L1 anchor contract (canonical reference copy)
  anchor-client/      — Off-chain anchor submit and verify clients
  artifact-tools/     — Deterministic artifact hash generator
  node-operations/    — Node operational procedures
  architecture/       — All design and specification documents
  examples/           — Sample artifacts and anchor ledger outputs
```

---

## Quick Start

### Hash an artifact
```
cd artifact-tools
go run main.go sample-artifact.json
```

### Submit an anchor
```
cd anchor-client
go run ./cmd/submit <artifactHash> <parentHash>
```

### Verify an anchor
```
cd anchor-client
go run ./cmd/verify <anchorId> <expectedArtifactHash> <expectedParentHash>
```

---

## Key Properties

- Deterministic — same artifact always produces same hash
- Immutable — anchors cannot be modified after submission
- Auditable — every anchor is retrievable and verifiable
- Observable — all pipeline stages produce inspectable output
- Replaceable — contract layer is swappable for real on-chain implementation

---

## Documentation

All design documents are in `architecture/`.

| Document | Purpose |
|---|---|
| `l1-l2-architecture.md` | Structural roles and flow diagram |
| `l2-state-root-definition.md` | Artifact format and hashing rules |
| `artifact-hash-spec.md` | Hash algorithm and determinism proof |
| `anchor-client-usage.md` | Submit and verify command usage |
| `anchor-verification-flow.md` | Verification steps and failure conditions |
| `l2-anchor-flow-simulation.md` | Full pipeline simulation |
| `anchor-lineage-proof.md` | 3-anchor lineage chain proof |
| `end-to-end-anchor-pipeline.md` | Complete system demonstration |
| `l1-anchor-readiness-report.md` | L1 readiness confirmation |
| `l2-integration-guidelines.md` | How L2 chains integrate |
