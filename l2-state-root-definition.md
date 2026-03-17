# L2 State Root Definition — BHIV Sovereign Blockchain

## What an L2 State Root Is

An L2 state root is a deterministic snapshot of an L2 application chain's state at a specific block height. It is not the full state — it is a structured artifact that summarises the state in a form that can be hashed and anchored to L1.

The state root is never stored raw on L1. Only its SHA-256 hash is anchored.

---

## Artifact Structure

Every L2 state root artifact contains exactly four fields:

| Field | Type | Description |
|---|---|---|
| `application_state_root` | string (hex) | Merkle root of the current application state trie |
| `registry_snapshot` | string (hex) | Hash of the current registry state (accounts, contracts, identities) |
| `projection_log_root` | string (hex) | Merkle root of the ordered projection event log |
| `replay_proof_hash` | string (hex) | Hash of the replay proof bundle for this snapshot |

All field values are lowercase hex strings. No other fields are permitted in the artifact.

---

## Hashing Method

Hashing is deterministic SHA-256 applied to the canonical JSON serialisation of the artifact.

Canonical JSON rules:
1. Keys are sorted alphabetically
2. No whitespace between tokens
3. All string values are lowercase hex
4. No additional fields

The hash is output as a lowercase hex string (64 characters).

---

## JSON Artifact Examples

### Example 1 — Genesis Snapshot

```json
{
  "application_state_root": "a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2",
  "projection_log_root": "1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b",
  "registry_snapshot": "b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3",
  "replay_proof_hash": "c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"
}
```

### Example 2 — Post-Transaction Snapshot

```json
{
  "application_state_root": "f0e1d2c3b4a5f6e7d8c9b0a1f2e3d4c5b6a7f8e9d0c1b2a3f4e5d6c7b8a9f0e1",
  "projection_log_root": "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b",
  "registry_snapshot": "1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c",
  "replay_proof_hash": "2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d"
}
```

---

## Determinism Guarantee

The same artifact JSON, when serialised with sorted keys and no whitespace, must always produce the same SHA-256 hash. This is the anchoring invariant. Any deviation in field order, casing, or whitespace will produce a different hash and will fail verification.

---

## What Is NOT Included in the Artifact

- Raw transaction data
- Full state trie nodes
- Block headers
- Validator signatures
- Timestamps (timestamps are assigned by the L1 anchor contract, not the artifact)
