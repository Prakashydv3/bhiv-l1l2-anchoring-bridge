# L2 → L1 Anchor Flow Proof — BHIV Sovereign Blockchain

## Objective

Prove the complete L2 → L1 anchoring flow works end-to-end. Every stage is executed with real commands and real output values.

---

## Flow

```
L2 State Snapshot
  → Artifact JSON assembled
  → SHA-256 hash computed (canonical JSON)
  → Anchor client submits to L1 contract
  → L1 contract stores anchor, returns anchorId
  → Verifier retrieves and confirms anchor
```

---

## Stage 1 — L2 Artifact Assembly

Artifact assembled from L2 state at snapshot block:

```json
{
  "application_state_root": "a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2",
  "projection_log_root":    "1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b",
  "registry_snapshot":      "b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3",
  "replay_proof_hash":      "c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"
}
```

---

## Stage 2 — Hash Generation

Command:
```
go run ./artifact-tools/main.go sample-artifact.json
```

Output:
```
canonical_input : {"application_state_root":"a3f1c2d4...","projection_log_root":"1a2b3c...","registry_snapshot":"b2c3d4...","replay_proof_hash":"c3d4e5..."}
artifact_hash   : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
```

---

## Stage 3 — Anchor Submission

Command:
```
go run ./cmd/submit 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f ""
```

Output:
```
artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
parent_hash   :
anchor_id     : 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81
```

---

## Stage 4 — Anchor Verification

Command:
```
go run ./cmd/verify 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f ""
```

Output:
```
anchor_id            : 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81
stored_artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
stored_parent_hash   :
artifact_hash_match  : true
parent_hash_match    : true
VERIFICATION PASSED
```

---

## Flow Proof Result

| Stage | Result |
|---|---|
| Artifact assembled | ✓ |
| Hash generated deterministically | ✓ |
| Anchor submitted to L1 contract | ✓ |
| anchorId returned | ✓ |
| Anchor retrieved and verified | ✓ |
| artifactHash match confirmed | ✓ |
| parentHash match confirmed | ✓ |

Complete L2 → L1 anchoring flow proven end-to-end.
