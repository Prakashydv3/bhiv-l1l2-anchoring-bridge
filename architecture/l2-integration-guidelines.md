# L2 Integration Guidelines — BHIV Sovereign Blockchain

## Purpose

This document defines how real L2 application chains integrate with the BHIV L1 anchoring bridge. Any application chain that follows these guidelines can commit state roots to L1 and participate in the BHIV sovereign ecosystem.

---

## 1. How Applications Produce State Roots

At a defined block height or time interval, the L2 application chain assembles a state root artifact. The artifact must contain exactly these four fields:

| Field | Source |
|---|---|
| `application_state_root` | Merkle root of the current application state trie |
| `registry_snapshot` | Hash of the current registry state (accounts, contracts, identities) |
| `projection_log_root` | Merkle root of the ordered projection event log |
| `replay_proof_hash` | Hash of the replay proof bundle for this snapshot |

All values must be lowercase hex strings. No additional fields are permitted.

Example artifact:
```json
{
  "application_state_root": "<32-byte hex>",
  "projection_log_root":    "<32-byte hex>",
  "registry_snapshot":      "<32-byte hex>",
  "replay_proof_hash":      "<32-byte hex>"
}
```

---

## 2. How Roots Are Hashed

The artifact must be serialised to canonical JSON before hashing:

- Keys sorted alphabetically
- No whitespace between tokens
- All string values lowercase hex
- Encoding UTF-8

SHA-256 is applied to the canonical JSON bytes. The output is a lowercase hex string (64 characters). This is the `artifactHash`.

Tool: `artifact-hash-generator/main.go`

```
go run ./artifact-hash-generator/main.go <artifact.json>
```

The same artifact must always produce the same `artifactHash`. This is the anchoring invariant.

---

## 3. When Anchors Are Submitted

Anchors should be submitted at consistent, predictable intervals. Recommended triggers:

| Trigger | Description |
|---|---|
| Block interval | Every N blocks on the L2 chain (e.g. every 100 blocks) |
| Time interval | Every fixed time window (e.g. every 10 minutes) |
| Epoch boundary | At the end of each defined L2 epoch |

Rules:
- Each anchor must reference the `anchorId` of the previous anchor as its `parentHash`
- The first anchor submitted by a chain has an empty `parentHash` (genesis)
- Anchors must be submitted in order — gaps in the lineage break verifiability

Submission command:
```
go run ./cmd/submit <artifactHash> <parentHash>
```

---

## 4. How Replay Proofs Reference Anchors

A replay proof is a bundle that allows an external verifier to reconstruct the L2 state from a known starting point. Replay proofs must reference anchors as follows:

- The `replay_proof_hash` field in the artifact is the SHA-256 hash of the full replay proof bundle
- The replay proof bundle must include the `anchorId` of the anchor it corresponds to
- Any verifier replaying L2 state must first retrieve the anchor from L1 using `anchorId`, verify the `artifactHash`, then apply the replay proof

This ensures that replay proofs are anchored to immutable L1 commitments and cannot be substituted or tampered with.

---

## 5. Integration Checklist

| Step | Action |
|---|---|
| 1 | Implement state root artifact assembly in the L2 application |
| 2 | Integrate `artifact-hash-generator` to produce `artifactHash` |
| 3 | Store the previous `anchorId` in L2 state for use as `parentHash` |
| 4 | Call `anchor-submit-client` at each anchor interval |
| 5 | Store returned `anchorId` in L2 state |
| 6 | Include `anchorId` reference in all replay proof bundles |
| 7 | Run `anchor-verifier` after each submission to confirm integrity |

---

## 6. Boundary Rules for L2 Chains

| Allowed | Prohibited |
|---|---|
| Assemble artifact JSON | Modify artifact fields after hashing |
| Submit `artifactHash` to L1 via anchor client | Write directly to L1 storage |
| Reference `anchorId` in replay proofs | Submit anchors out of sequence |
| Verify own anchors using the verifier | Skip `parentHash` linkage after genesis |
