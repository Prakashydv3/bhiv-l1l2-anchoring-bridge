# Anchor Lineage Proof — BHIV Sovereign Blockchain

## Purpose

This document proves that sequential L2 state root anchors can be linked into a continuous, verifiable chain on the BHIV L1. Each anchor references the previous anchor's `anchorId` as its `parentHash`, forming an unbroken lineage from genesis forward.

---

## Lineage Sequence

Three snapshots were anchored in sequence. Each was submitted and independently verified.

---

### Snapshot 1 — Genesis

```
artifact_hash : a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2
parent_hash   : (none — genesis)
anchor_id     : 40becb5a2ab37814a5547b92314602d786531f0e29dd11f06a8affbd87fe0afd
```

Verification:
```
artifact_hash_match : true
parent_hash_match   : true
VERIFICATION PASSED
```

---

### Snapshot 2 — Linked to Snapshot 1

```
artifact_hash : b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3
parent_hash   : 40becb5a2ab37814a5547b92314602d786531f0e29dd11f06a8affbd87fe0afd
anchor_id     : 44dac8b3e23361d3a7bafb5e51c523095dd2cd8c9fa364744bac4f7e6d1a6749
```

Verification:
```
artifact_hash_match : true
parent_hash_match   : true
VERIFICATION PASSED
```

---

### Snapshot 3 — Linked to Snapshot 2

```
artifact_hash : c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4
parent_hash   : 44dac8b3e23361d3a7bafb5e51c523095dd2cd8c9fa364744bac4f7e6d1a6749
anchor_id     : 3b472e20202aaa08cb08ad869f3462df095bcee90b300742a6ffccb9f1c51c89
```

Verification:
```
artifact_hash_match : true
parent_hash_match   : true
VERIFICATION PASSED
```

---

## Lineage Chain Diagram

```
[SNAPSHOT 1 — GENESIS]
anchor_id : 40becb5a2ab37814a5547b92314602d786531f0e29dd11f06a8affbd87fe0afd
artifact  : a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2
parent    : (none)
      │
      ▼
[SNAPSHOT 2]
anchor_id : 44dac8b3e23361d3a7bafb5e51c523095dd2cd8c9fa364744bac4f7e6d1a6749
artifact  : b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3
parent    : 40becb5a2ab37814a5547b92314602d786531f0e29dd11f06a8affbd87fe0afd
      │
      ▼
[SNAPSHOT 3]
anchor_id : 3b472e20202aaa08cb08ad869f3462df095bcee90b300742a6ffccb9f1c51c89
artifact  : c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4
parent    : 44dac8b3e23361d3a7bafb5e51c523095dd2cd8c9fa364744bac4f7e6d1a6749
```

---

## Lineage Proof Result

| Check | Result |
|---|---|
| Snapshot 1 artifact hash verified | ✓ |
| Snapshot 2 artifact hash verified | ✓ |
| Snapshot 3 artifact hash verified | ✓ |
| Snapshot 2 parent links to Snapshot 1 | ✓ |
| Snapshot 3 parent links to Snapshot 2 | ✓ |
| Full 3-anchor chain unbroken | ✓ |

Parent chain continuity confirmed across all three sequential anchors.
