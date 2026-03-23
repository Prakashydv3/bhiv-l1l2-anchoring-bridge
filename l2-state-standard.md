# L2 State Standard — BHIV Sovereign Blockchain

## Objective

Define the canonical standard for what an L2 application chain produces for anchoring. This standard eliminates ambiguity and hidden assumptions from the L2 → L1 commitment process.

---

## State Snapshot Format

An L2 state snapshot is a structured artifact containing exactly four fields. No more, no fewer.

```
StateRootArtifact {
    application_state_root  string  // Merkle root of application state trie
    projection_log_root     string  // Merkle root of ordered projection event log
    registry_snapshot       string  // Hash of registry state
    replay_proof_hash       string  // Hash of replay proof bundle
}
```

All values are lowercase hex strings representing 32-byte (256-bit) hashes.

---

## State Root Generation Logic

### Step 1 — Compute application_state_root
Apply a Merkle tree over all current application state entries. The root is the SHA-256 Merkle root of the state trie at the snapshot block height.

### Step 2 — Compute registry_snapshot
Hash the serialised registry state (all accounts, contracts, and identity records) using SHA-256.

### Step 3 — Compute projection_log_root
Apply a Merkle tree over the ordered sequence of projection events since the last snapshot. The root is the SHA-256 Merkle root of the event log.

### Step 4 — Compute replay_proof_hash
Assemble the replay proof bundle (ordered list of state transitions from the previous snapshot to this one). Hash the bundle using SHA-256.

### Step 5 — Assemble artifact JSON
Combine all four values into the canonical artifact JSON structure.

### Step 6 — Hash the artifact
Apply canonical JSON serialisation (sorted keys, no whitespace) and SHA-256 to produce the `artifactHash`.

---

## No Ambiguity Rules

| Rule | Requirement |
|---|---|
| Field count | Exactly 4 — no optional fields |
| Value format | Lowercase hex, 64 characters |
| Snapshot trigger | Defined interval only (block height or epoch boundary) |
| Ordering | Projection log must be ordered — no unordered sets |
| Replay proof | Must cover all transitions since previous snapshot — no gaps |

---

## What the L2 State Standard Does NOT Include

- Validator signatures (L1 does not validate L2 consensus)
- Block headers (not part of the commitment)
- Timestamps (assigned by L1 anchor contract at submission time)
- Raw transaction data (too large — only roots and hashes are committed)
- Governance state (out of scope for anchoring)

---

## Canonical Artifact Example

```json
{
  "application_state_root": "a3f1c2d4e5b6a7f8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2",
  "projection_log_root":    "1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1a2b",
  "registry_snapshot":      "b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3",
  "replay_proof_hash":      "c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4"
}
```

Resulting `artifactHash`:
```
6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
```
