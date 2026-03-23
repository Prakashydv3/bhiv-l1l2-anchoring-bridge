# Anchor Verification Flow — BHIV Sovereign Blockchain

## Purpose

The anchor verification pipeline confirms that an anchor stored on L1 is correct. It checks two things:

1. The `artifactHash` stored in the anchor matches the hash recomputed from the original artifact
2. The `parentHash` stored in the anchor correctly references the previous anchor in the chain

Verification is always performed off-chain. The L1 contract only stores — it does not validate.

---

## Verification Steps

```
Step 1 — Obtain the original artifact JSON
Step 2 — Recompute SHA-256 hash using canonical JSON rules (sorted keys, no whitespace)
Step 3 — Retrieve the anchor record from the contract store using anchorId
Step 4 — Compare recomputed hash against stored artifactHash
Step 5 — Compare expected parentHash against stored parentHash
Step 6 — Emit VERIFICATION PASSED or VERIFICATION FAILED
```

---

## Flow Diagram

```
Original Artifact JSON
        │
        ▼
Canonical JSON Serialisation
(sorted keys, no whitespace)
        │
        ▼
SHA-256 Hash
(recomputed_artifact_hash)
        │
        ├──────────────────────────────────┐
        │                                  │
        ▼                                  ▼
contract.GetAnchor(anchorId)     expected_artifact_hash
        │                                  │
        ▼                                  │
stored_artifact_hash ◄─────── compare ────┘
        │
        ▼
stored_parent_hash ◄────────── compare ──── expected_parent_hash
        │
        ▼
VERIFICATION PASSED / FAILED
```

---

## What Each Check Confirms

| Check | What it proves |
|---|---|
| `artifactHash` match | The artifact committed to L1 has not been altered since anchoring |
| `parentHash` match | This anchor correctly links to the previous anchor — chain continuity is intact |

---

## Failure Conditions

| Failure | Cause |
|---|---|
| `artifact_hash_match: false` | Artifact was tampered with, or wrong artifact was provided for verification |
| `parent_hash_match: false` | Anchor was submitted with wrong parent, or lineage was broken |
| `anchor not found` | anchorId does not exist in the contract store — anchor was never submitted |

---

## Command

```
go run ./cmd/verify <anchorId> <expectedArtifactHash> [expectedParentHash]
```

Exit code `0` = VERIFICATION PASSED
Exit code `1` = VERIFICATION FAILED

---

## Proven Verification Result

Anchor submitted in Day 2 simulation:

```
anchorId     : 660eb771f8b2311bfc0cb4158ca13f2a549548e05eda91ebe231339be17dc5a4
artifactHash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
parentHash   : (genesis — empty)
```

Verification output:

```
artifact_hash_match  : true
parent_hash_match    : true
VERIFICATION PASSED
```
