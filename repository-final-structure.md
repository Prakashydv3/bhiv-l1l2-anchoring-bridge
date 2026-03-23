# Repository Final Structure — BHIV Sovereign Blockchain

## Canonical Directory Layout

```
root/
  contracts/
    contract.go                   — L1 anchor contract (canonical reference)

  anchor-client/
    go.mod
    contract/
      contract.go                 — Local copy used by anchor-client module
    cmd/
      submit/
        main.go                   — anchor-submit-client binary
      verify/
        main.go                   — anchor-verifier binary

  artifact-tools/
    go.mod
    main.go                       — Deterministic artifact hash generator
    sample-artifact.json          — Reference test artifact

  node-operations/                — Node operational procedures (reserved)

  architecture/
    l1-l2-architecture.md
    l2-state-root-definition.md
    artifact-hash-spec.md
    anchor-client-usage.md
    anchor-verification-flow.md
    l2-anchor-flow-simulation.md
    anchor-lineage-proof.md
    end-to-end-anchor-pipeline.md
    l1-anchor-readiness-report.md
    l2-integration-guidelines.md

  examples/
    anchors.json                  — Sample anchor ledger from simulation runs

  README.md
  .gitignore
```

---

## What Was Removed

| Item | Reason |
|---|---|
| `artifact-hash-generator/artifact-hash-generator.exe` | Compiled binary — not a repository artifact |
| `anchor-client/anchors.json` (root) | Runtime-generated — moved to `examples/`, excluded from commits via `.gitignore` |
| Fragmented flat file layout | Replaced by canonical folder structure |

---

## Module Boundaries

| Module | Path | Responsibility |
|---|---|---|
| `artifact-hash-generator` | `artifact-tools/` | Canonical JSON serialisation and SHA-256 hashing |
| `anchor-client` | `anchor-client/` | Anchor submission and verification against contract store |

---

## Consolidation Rules

- Each component lives in exactly one canonical folder
- No component duplicates logic from another
- All documentation lives in `architecture/`
- All example outputs live in `examples/`
- Binaries and runtime files are excluded via `.gitignore`
