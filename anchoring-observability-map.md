# Anchoring Observability Map — BHIV Sovereign Blockchain

## Objective

Make every stage of the anchoring pipeline inspectable. Map each signal to its meaning and failure mode so operators can trace issues without ambiguity.

---

## Observable Stages

```
Stage 1: Artifact Input
Stage 2: Canonical JSON Serialisation
Stage 3: Hash Generation
Stage 4: Anchor Submission
Stage 5: Anchor Storage
Stage 6: Anchor Retrieval
Stage 7: Verification
```

---

## Stage 1 — Artifact Input

**What is logged:**
- Raw artifact JSON file path
- Parsed field count
- Field names present

**Success signal:**
```
Artifact loaded: sample-artifact.json
Fields: 4
```

**Failure signals:**

| Signal | Meaning | Action |
|---|---|---|
| `error reading file` | File does not exist or is unreadable | Check file path |
| `error parsing artifact JSON` | Malformed JSON or missing required fields | Validate artifact structure against `l2-state-standard.md` |

---

## Stage 2 — Canonical JSON Serialisation

**What is logged:**
```
canonical_input : {"application_state_root":"...","projection_log_root":"...","registry_snapshot":"...","replay_proof_hash":"..."}
```

**Success signal:**
- Keys appear in alphabetical order
- No whitespace between tokens
- Output is valid compact JSON

**Failure signals:**

| Signal | Meaning | Action |
|---|---|---|
| Keys not sorted | Canonical serialisation broken | Check `canonicalJSON()` implementation |
| Whitespace present | Serialisation not compact | Check manual JSON construction logic |

---

## Stage 3 — Hash Generation

**What is logged:**
```
artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
```

**Success signal:**
- 64-character lowercase hex string
- Same input always produces same hash

**Failure signals:**

| Signal | Meaning | Action |
|---|---|---|
| Hash length ≠ 64 | SHA-256 output corrupted | Check `hashArtifact()` implementation |
| Different hash on replay | Non-deterministic serialisation | Re-run determinism proof from Phase 2 |

---

## Stage 4 — Anchor Submission

**What is logged:**
```
artifact_hash : <hash>
parent_hash   : <parentHash or empty>
anchor_id     : <anchorId>
```

**Success signal:**
- `anchor_id` returned
- Exit code 0

**Failure signals:**

| Signal | Meaning | Action |
|---|---|---|
| `usage: submit <artifactHash> [parentHash]` | Missing required argument | Provide `artifactHash` |
| `error: <message>` | Contract store write failure | Check file permissions on `anchors.json` |

---

## Stage 5 — Anchor Storage

**What is logged:**
- Anchor record written to `anchors.json`

**Success signal:**
```json
{
  "anchor_id": "...",
  "artifact_hash": "...",
  "parent_hash": "...",
  "timestamp": 1700000000000000000
}
```

**Failure signals:**

| Signal | Meaning | Action |
|---|---|---|
| `anchors.json` not updated | Write failure | Check disk space and file permissions |
| Duplicate `anchor_id` | Timestamp collision (extremely rare) | Re-submit |

---

## Stage 6 — Anchor Retrieval

**What is logged:**
```
anchor_id            : <anchorId>
stored_artifact_hash : <hash>
stored_parent_hash   : <parentHash>
```

**Success signal:**
- Anchor found
- All fields populated

**Failure signals:**

| Signal | Meaning | Action |
|---|---|---|
| `anchor not found: <anchorId>` | Anchor does not exist in store | Verify `anchorId` is correct |
| `error: <message>` | Store read failure | Check `anchors.json` is readable |

---

## Stage 7 — Verification

**What is logged:**
```
artifact_hash_match : true/false
parent_hash_match   : true/false
VERIFICATION PASSED / FAILED
```

**Success signal:**
```
VERIFICATION PASSED
exit code: 0
```

**Failure signals:**

| Signal | Meaning | Action |
|---|---|---|
| `artifact_hash_match: false` | Stored hash does not match expected | Artifact was tampered with or wrong artifact provided |
| `parent_hash_match: false` | Parent linkage broken | Anchor submitted with wrong parent or lineage corrupted |
| `VERIFICATION FAILED` | One or both checks failed | Inspect which check failed and trace back to submission |

---

## Lineage Validation

**What is logged:**
```json
[
  { "position": 1, "anchor_id": "...", "link_valid": true },
  { "position": 2, "anchor_id": "...", "link_valid": false }
]
LINEAGE INTACT / BROKEN
```

**Success signal:**
```
LINEAGE INTACT
exit code: 0
```

**Failure signals:**

| Signal | Meaning | Action |
|---|---|---|
| `link_valid: false` at position N | Anchor N's `parentHash` does not match anchor N-1's `anchorId` | Check anchor submission order |
| `LINEAGE BROKEN` | One or more links invalid | Use lineage output JSON to identify break point |

---

## Observability Summary

| Stage | Success Output | Failure Output | Exit Code |
|---|---|---|---|
| Artifact input | Fields: 4 | `error reading file` / `error parsing` | 1 |
| Hash generation | `artifact_hash: <64-char hex>` | Hash length ≠ 64 | 1 |
| Anchor submission | `anchor_id: <id>` | `usage:` / `error:` | 1 |
| Anchor retrieval | All fields populated | `anchor not found` | 1 |
| Verification | `VERIFICATION PASSED` | `VERIFICATION FAILED` | 1 |
| Lineage | `LINEAGE INTACT` | `LINEAGE BROKEN` | 1 |

Every failure condition produces a distinct signal. Every signal maps to a specific corrective action. The system is fully observable.
