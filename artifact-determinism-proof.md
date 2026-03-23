# Artifact Determinism Proof — BHIV Sovereign Blockchain

## Objective

Prove that the artifact hash generator produces identical output for the same artifact values regardless of input field order, execution time, or execution environment.

---

## Validation Rules

The following rules are enforced before hashing:

| Rule | Enforcement |
|---|---|
| Exactly 4 fields required | `application_state_root`, `projection_log_root`, `registry_snapshot`, `replay_proof_hash` |
| All values must be non-empty strings | Enforced by Go struct unmarshalling |
| Keys sorted alphabetically before hashing | Enforced in `canonicalJSON()` |
| No whitespace in serialised output | Enforced by manual JSON construction |
| Encoding UTF-8 | Go string default |

---

## Test Artifact

`sample-artifact.json` (standard field order):
```json
{
  "application_state_root": "a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2",
  "projection_log_root":    "1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b",
  "registry_snapshot":      "b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3",
  "replay_proof_hash":      "c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"
}
```

`sample-artifact-reversed.json` (reversed field order — same values):
```json
{
  "replay_proof_hash":      "c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4",
  "registry_snapshot":      "b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3",
  "projection_log_root":    "1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b",
  "application_state_root": "a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2"
}
```

---

## Reproducibility Logs

### Run 1 — standard field order
```
canonical_input : {"application_state_root":"a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2","projection_log_root":"1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b","registry_snapshot":"b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3","replay_proof_hash":"c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"}
artifact_hash   : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
```

### Run 2 — standard field order (second execution)
```
canonical_input : {"application_state_root":"a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2","projection_log_root":"1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b","registry_snapshot":"b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3","replay_proof_hash":"c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"}
artifact_hash   : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
```

### Run 3 — reversed field order (same values)
```
canonical_input : {"application_state_root":"a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2","projection_log_root":"1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b","registry_snapshot":"b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3","replay_proof_hash":"c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"}
artifact_hash   : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
```

---

## Determinism Result

| Test | Hash | Match |
|---|---|---|
| Run 1 (standard order) | `6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f` | — |
| Run 2 (standard order) | `6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f` | ✓ |
| Run 3 (reversed order) | `6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f` | ✓ |

All three runs produce identical canonical input and identical hash. Determinism confirmed across independent executions and input field order variations.
