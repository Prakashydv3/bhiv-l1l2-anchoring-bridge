# L1/L2 Architecture — BHIV Sovereign Blockchain

## Role of BHIV L1 Chain

The BHIV L1 chain is the **sovereign truth spine**. It does not execute application logic. Its sole responsibility is to store immutable anchor commitments submitted by L2 chains. Once an anchor is written to L1, it cannot be altered or removed.

L1 provides:
- Immutable anchor storage via the anchor contract
- Anchor event emission for off-chain indexers
- Parent-child lineage linking between sequential anchors

## Role of L2 Application Chains

L2 chains are execution environments for BHIV applications. They process transactions, maintain application state, and produce periodic state root snapshots. L2 chains do not store their own history on L1 — they commit a hash of their state to L1 at defined intervals.

L2 provides:
- Application state execution
- State root generation
- Replay proof construction
- Anchor submission trigger

## Where the Anchor Contract Sits

The anchor contract lives on the **BHIV L1 chain**. It is a stateful contract that:
- Accepts `artifactHash` and `parentHash` from the anchor client
- Assigns a deterministic `anchorId`
- Emits an `AnchorCommitted` event

The anchor contract does not validate L2 state — it only stores the commitment hash. Validation is the responsibility of the off-chain verification pipeline.

## How State Commitments Flow

```
L2 State Root
  → Artifact JSON assembled (application_state_root, registry_snapshot, projection_log_root, replay_proof_hash)
  → SHA-256 hash computed deterministically
  → Anchor Client submits hash to L1 Anchor Contract
  → L1 Anchor Contract stores commitment, emits AnchorCommitted event
  → Off-chain verifier retrieves anchor, checks artifactHash and parentHash linkage
```

## Architecture Diagram

```
┌─────────────────────────────────┐
│         L2 Application Chain    │
│                                 │
│  Application State              │
│  Registry Snapshot              │
│  Projection Log                 │
│  Replay Proof                   │
│         │                       │
│         ▼                       │
│   Artifact JSON Assembly        │
└────────────┬────────────────────┘
             │
             ▼
┌─────────────────────────────────┐
│     Artifact Hash Generator     │
│                                 │
│  Input:  Artifact JSON          │
│  Output: SHA-256 Hash           │
└────────────┬────────────────────┘
             │
             ▼
┌─────────────────────────────────┐
│        Anchor Client            │
│   (Off-Chain Bridge Layer)      │
│                                 │
│  Submits artifactHash +         │
│  parentHash to L1 contract      │
└────────────┬────────────────────┘
             │
             ▼
┌─────────────────────────────────┐
│      BHIV L1 Anchor Contract    │
│                                 │
│  Stores: anchorId               │
│          artifactHash           │
│          parentHash             │
│          timestamp              │
│  Emits:  AnchorCommitted event  │
└────────────┬────────────────────┘
             │
             ▼
┌─────────────────────────────────┐
│   Off-Chain Verification Layer  │
│                                 │
│  Retrieves anchor by anchorId   │
│  Verifies artifactHash          │
│  Verifies parentHash linkage    │
└─────────────────────────────────┘
```

## Boundary Rules

| Layer | Responsibility | Prohibited |
|---|---|---|
| L1 Chain | Store anchor commitments | Execute L2 logic |
| L2 Chain | Produce state roots | Write directly to L1 storage |
| Anchor Client | Submit hashes to L1 | Modify consensus or validation |
| Anchor Contract | Record and emit anchors | Validate L2 state correctness |
| Verifier | Check hash and lineage | Alter stored anchors |
