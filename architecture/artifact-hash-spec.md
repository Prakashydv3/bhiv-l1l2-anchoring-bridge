# Artifact Hash Specification — BHIV Sovereign Blockchain

## Purpose

This document specifies the deterministic hashing process used to produce an `artifactHash` from an L2 state root artifact. The `artifactHash` is the value submitted to the L1 anchor contract.

---

## Hash Algorithm

SHA-256, applied to the canonical JSON serialisation of the artifact.

Output: lowercase hex string, 64 characters.

---

## Canonical JSON Rules

The following rules must be applied before hashing. Any deviation produces a different hash.

| Rule | Requirement |
|---|---|
| Key order | Alphabetically sorted |
| Whitespace | None (no spaces, no newlines) |
| String values | Lowercase hex only |
| Extra fields | Not permitted |
| Encoding | UTF-8 |

Canonical key order for the L2 state root artifact:

1. `application_state_root`
2. `projection_log_root`
3. `registry_snapshot`
4. `replay_proof_hash`

---

## Implementation

Location: `artifact-hash-generator/main.go`

Entry point: `main()`

Core functions:

- `canonicalJSON(artifact StateRootArtifact) ([]byte, error)` — produces sorted, compact JSON bytes
- `hashArtifact(artifact StateRootArtifact) (string, []byte, error)` — returns hex hash and canonical input

Usage:

```
go run main.go <artifact.json>
```

---

## Proven Determinism

Input artifact (`sample-artifact.json`):

```json
{
  "application_state_root": "a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2",
  "registry_snapshot":      "b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3",
  "projection_log_root":    "1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b",
  "replay_proof_hash":      "c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"
}
```

Canonical JSON produced (keys sorted, no whitespace):

```
{"application_state_root":"a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2","projection_log_root":"1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b","registry_snapshot":"b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3","replay_proof_hash":"c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"}
```

SHA-256 hash (run 1): `6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f`

SHA-256 hash (run 2): `6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f`

Determinism confirmed: identical hash across independent executions.

---

## Invariant

> The same artifact fields with the same values must always produce the same `artifactHash`. This is the anchoring invariant. The L1 anchor contract stores this hash. The off-chain verifier recomputes it from the original artifact and compares. Any mismatch indicates tampering or serialisation error.
