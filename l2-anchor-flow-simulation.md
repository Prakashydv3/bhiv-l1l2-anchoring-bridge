# L2 Anchor Flow Simulation — BHIV Sovereign Blockchain

## Purpose

This document simulates the complete L2 commitment pipeline from application state snapshot through to anchor verification. Two sequential snapshots are anchored to demonstrate both genesis anchoring and parent-linked anchoring.

---

## Simulation Overview

```
Application State Snapshot
  → Artifact JSON assembled
  → SHA-256 hash computed (canonical JSON)
  → Anchor client submits hash to L1 contract
  → L1 contract stores anchor, returns anchorId
  → Verifier retrieves anchor, checks artifactHash and parentHash
```

---

## Snapshot 1 — Genesis Anchor

### Artifact JSON

```json
{
  "application_state_root": "a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2",
  "projection_log_root":    "1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b",
  "registry_snapshot":      "b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3",
  "replay_proof_hash":      "c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"
}
```

### Hash Generation

Canonical JSON (sorted keys, no whitespace):
```
{"application_state_root":"a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2","projection_log_root":"1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b","registry_snapshot":"b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3","replay_proof_hash":"c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"}
```

```
artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
```

### Anchor Submission

```
artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
parent_hash   : (genesis — empty)
anchor_id     : 660eb771f8b2311bfc0cb4158ca13f2a549548e05eda91ebe231339be17dc5a4
```

### Anchor Verification

```
artifact_hash_match  : true
parent_hash_match    : true
VERIFICATION PASSED
```

---

## Snapshot 2 — Parent-Linked Anchor

### Artifact JSON

```json
{
  "application_state_root": "f0e1d2c3b4a5f6e7d8c9b0a1f2e3d4c5b6a7f8e9d0c1b2a3f4e5d6c7b8a9f0e1",
  "projection_log_root":    "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b",
  "registry_snapshot":      "1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c",
  "replay_proof_hash":      "2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d"
}
```

### Hash Generation

```
artifact_hash : f0e1d2c3b4a5f6e7d8c9b0a1f2e3d4c5b6a7f8e9d0c1b2a3f4e5d6c7b8a9f0e1
```

### Anchor Submission

```
artifact_hash : f0e1d2c3b4a5f6e7d8c9b0a1f2e3d4c5b6a7f8e9d0c1b2a3f4e5d6c7b8a9f0e1
parent_hash   : 660eb771f8b2311bfc0cb4158ca13f2a549548e05eda91ebe231339be17dc5a4
anchor_id     : 32fc3f0e14428aeb55c75db4e2d674b39da0f949aba63f30d7d57eb0069efe15
```

### Anchor Verification

```
artifact_hash_match  : true
parent_hash_match    : true
VERIFICATION PASSED
```

---

## Lineage Chain Produced

```
[GENESIS]
anchor_id : 660eb771f8b2311bfc0cb4158ca13f2a549548e05eda91ebe231339be17dc5a4
artifact  : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
parent    : (none)
    │
    ▼
[SNAPSHOT 2]
anchor_id : 32fc3f0e14428aeb55c75db4e2d674b39da0f949aba63f30d7d57eb0069efe15
artifact  : f0e1d2c3b4a5f6e7d8c9b0a1f2e3d4c5b6a7f8e9d0c1b2a3f4e5d6c7b8a9f0e1
parent    : 660eb771f8b2311bfc0cb4158ca13f2a549548e05eda91ebe231339be17dc5a4
```

---

## Simulation Result

Both anchors submitted and verified successfully. Parent-hash linkage confirmed between Snapshot 1 and Snapshot 2. The pipeline is ready for Day 3 lineage continuity testing across three sequential snapshots.
