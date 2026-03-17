# Anchor Client Usage — BHIV Sovereign Blockchain

## Overview

The anchor client is the off-chain bridge layer that submits L2 artifact hashes to the L1 anchor contract. It consists of two commands:

| Command | Purpose |
|---|---|
| `cmd/submit` | Submit an artifact hash and receive an anchorId |
| `cmd/verify` | Retrieve an anchor and verify its hash and lineage |

The anchor contract is simulated as a file-backed store (`anchors.json`) in the working directory. In production this is replaced by a real on-chain contract call.

---

## Submit Command

### Usage

```
go run ./cmd/submit <artifactHash> [parentHash]
```

- `artifactHash` — SHA-256 hex hash of the canonical artifact JSON (required)
- `parentHash` — anchorId of the previous anchor in the chain (empty string for genesis)

### What it does

1. Accepts `artifactHash` and `parentHash`
2. Calls `contract.CreateAnchor()` which assigns a deterministic `anchorId`
3. Persists the anchor record to `anchors.json`
4. Prints `anchorId`

### anchorId derivation

```
anchorId = SHA-256( artifactHash : parentHash : timestamp )
```

### Example — Genesis Anchor (no parent)

Input:
```
artifactHash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
parentHash   : (empty)
```

Output:
```
artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
parent_hash   :
anchor_id     : 660eb771f8b2311bfc0cb4158ca13f2a549548e05eda91ebe231339be17dc5a4
```

---

## Verify Command

### Usage

```
go run ./cmd/verify <anchorId> <expectedArtifactHash> [expectedParentHash]
```

- `anchorId` — the ID returned by the submit command (required)
- `expectedArtifactHash` — the hash the caller expects to be stored (required)
- `expectedParentHash` — the parent hash the caller expects (empty string for genesis)

### What it does

1. Retrieves the anchor record from `anchors.json` by `anchorId`
2. Compares `stored_artifact_hash` against `expectedArtifactHash`
3. Compares `stored_parent_hash` against `expectedParentHash`
4. Prints match results and exits with code 0 (pass) or 1 (fail)

### Example — Verify Genesis Anchor

Input:
```
anchorId             : 660eb771f8b2311bfc0cb4158ca13f2a549548e05eda91ebe231339be17dc5a4
expectedArtifactHash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
expectedParentHash   : (empty)
```

Output:
```
anchor_id            : 660eb771f8b2311bfc0cb4158ca13f2a549548e05eda91ebe231339be17dc5a4
stored_artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
stored_parent_hash   :
artifact_hash_match  : true
parent_hash_match    : true
VERIFICATION PASSED
```

---

## File Structure

```
anchor-client/
  contract/
    contract.go       — anchor store: CreateAnchor, GetAnchor
  cmd/
    submit/
      main.go         — anchor-submit-client binary
    verify/
      main.go         — anchor-verifier binary
  anchors.json        — persisted anchor ledger (created on first submit)
  go.mod
```
