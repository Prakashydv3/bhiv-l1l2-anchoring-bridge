# REVIEW_PACKET.md
## BHIV Sovereign Blockchain — Unified Anchoring Pipeline
## Task: Prakashkumar Yadav — L1/L2 Anchoring Bridge (Phases 1–10)

---

## Phase 1 — Entry Points

**Entry Point 1 — Artifact Hash Generator**
Path: `artifact-tools/main.go`
Purpose: Accepts artifact JSON, applies canonical JSON serialisation (sorted keys, no whitespace), produces deterministic SHA-256 hash

**Entry Point 2 — Anchor Submit Client**
Path: `anchor-client/cmd/submit/main.go`
Purpose: Accepts artifactHash and parentHash, submits to L1 anchor contract, returns anchorId

**Entry Point 3 — Anchor Verifier**
Path: `anchor-client/cmd/verify/main.go`
Purpose: Retrieves anchor by anchorId, verifies artifactHash and parentHash match

**Entry Point 4 — Lineage Checker**
Path: `anchor-client/cmd/lineage/main.go`
Purpose: Walks a sequence of anchorIds, validates parent-hash linking at each position, detects broken chains

---

## Phase 2 — Core Execution Files

**File 1 — artifact-tools/main.go**
Parses artifact JSON into a typed struct. Builds canonical JSON with alphabetically sorted keys and no whitespace. Applies SHA-256. Outputs 64-char lowercase hex hash.

**File 2 — anchor-client/cmd/submit/main.go**
Accepts artifactHash and optional parentHash. Calls `contract.CreateAnchor()`. Prints anchorId on success. Exits with code 1 on failure.

**File 3 — anchor-client/cmd/verify/main.go**
Accepts anchorId, expectedArtifactHash, expectedParentHash. Calls `contract.GetAnchor()`. Compares stored values against expected. Prints VERIFICATION PASSED or VERIFICATION FAILED. Exits with code 0 or 1.

**File 4 — anchor-client/cmd/lineage/main.go**
Accepts sequence of anchorIds. For each position i, checks that `anchor[i].parentHash == anchorId[i-1]`. Outputs JSON result per anchor. Prints LINEAGE INTACT or LINEAGE BROKEN. Exits with code 0 or 1.

**File 5 — anchor-client/contract/contract.go**
In-process simulation of the L1 anchor contract. Stores anchor records to `anchors.json`. Derives anchorId as SHA-256(artifactHash:parentHash:timestamp). Provides CreateAnchor and GetAnchor functions.

**File 6 — contracts/contract.go**
Canonical reference copy of the L1 anchor contract. Source of truth for contract interface definition.

---

## Phase 3 — Live Execution Flow

User action: L2 chain produces state snapshot

```
artifact JSON (sample-artifact.json)
  → artifact-tools/main.go              [canonical JSON + SHA-256]
  → anchor-client/cmd/submit/main.go    [CreateAnchor call → anchorId returned]
  → anchor-client/contract/contract.go  [stores record in anchors.json]
  → anchor-client/cmd/verify/main.go    [retrieves record, compares hashes]
  → VERIFICATION PASSED
  → anchor-client/cmd/lineage/main.go   [walks chain, validates parent links]
  → LINEAGE INTACT
```

---

## Phase 4 — Real Output Proof

**Hash Generator:**
```
canonical_input : {"application_state_root":"a3f1c2d4...","projection_log_root":"1a2b3c4d...","registry_snapshot":"b2c3d4e5...","replay_proof_hash":"c3d4e5f6..."}
artifact_hash   : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
```

**Anchor Submit:**
```
artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
parent_hash   :
anchor_id     : 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81
```

**Anchor Verify:**
```
anchor_id            : 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81
stored_artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
stored_parent_hash   :
artifact_hash_match  : true
parent_hash_match    : true
VERIFICATION PASSED
```

**Lineage Simulation (3-anchor chain):**
```
Anchor 1  artifact: 1111...  anchor_id: e20125668a...  parent: (genesis)   link_valid: true
Anchor 2  artifact: 2222...  anchor_id: ada7c75f6c...  parent: e20125668a  link_valid: true
Anchor 3  artifact: 3333...  anchor_id: 3bdd834d20...  parent: ada7c75f6c  link_valid: true

LINEAGE INTACT
```

**Determinism Proof:**
```
Run 1 (standard order)  → artifact_hash: 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
Run 2 (standard order)  → artifact_hash: 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
Run 3 (reversed order)  → artifact_hash: 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
```

---

## Phase 5 — Task Contribution Summary

**Built:**
- `artifact-tools/main.go` — deterministic SHA-256 artifact hashing utility
- `anchor-client/cmd/submit/main.go` — off-chain anchor submit client
- `anchor-client/cmd/verify/main.go` — anchor integrity verifier
- `anchor-client/cmd/lineage/main.go` — lineage continuity checker
- `anchor-client/contract/contract.go` — L1 anchor contract simulation
- `contracts/contract.go` — canonical contract reference copy
- All 10 phase deliverable documents
- `README.md`, `.gitignore`, `repository-final-structure.md`

**Modified:**
- Repository structure consolidated from flat layout into canonical folder structure

**Did NOT touch:**
- L1 consensus logic
- L1 block validation logic
- L1 transaction execution logic
- Any governance or token logic

---

## Phase 6 — Failure Cases

| Scenario | System Behavior |
|---|---|
| Missing `artifactHash` argument | `usage: submit <artifactHash> [parentHash]` printed to stderr — exit code 1 |
| Non-existent `anchorId` on verify | `error: anchor not found: <id>` — exit code 1 |
| Wrong `artifactHash` on verify | `artifact_hash_match: false` — `VERIFICATION FAILED` — exit code 1 |
| Wrong `parentHash` on verify | `parent_hash_match: false` — `VERIFICATION FAILED` — exit code 1 |
| Out-of-order anchors on lineage | `link_valid: false` at break point — `LINEAGE BROKEN` — exit code 1 |
| Non-existent anchor in lineage chain | `error: anchor not found` in JSON output — `LINEAGE BROKEN` — exit code 1 |
| Artifact fields in wrong order | Canonical JSON re-sorts keys — identical hash produced — no failure |

---

## Phase 7 — Proof of Execution

All modules build with zero errors:
```
$ go build ./...   [artifact-tools]    → BUILD_OK
$ go build ./...   [anchor-client]     → BUILD_OK
```

All 10 phase deliverables produced and verified:
```
repository-final-structure.md     ✓
artifact-determinism-proof.md     ✓
anchor-client-stability-report.md ✓
anchor-verification-proof.md      ✓
l2-state-standard.md              ✓
l2-l1-anchor-flow-proof.md        ✓
lineage-continuity-report.md      ✓
replay-consistency-proof.md       ✓
anchoring-observability-map.md    ✓
mainnet-readiness-report.md       ✓
```

Mainnet simulation result:
```
3 chained anchors submitted and verified    ✓
Replay consistency confirmed                ✓
Wrong artifact hash detected                ✓
Wrong parent hash detected                  ✓
Non-existent anchor handled cleanly         ✓
No corruption under any tested condition    ✓
```
