# Replay Consistency Proof — BHIV Sovereign Blockchain

## Objective

Prove that re-running the same artifacts through the full pipeline produces identical hash outputs at every stage, and that previously submitted anchors remain verifiable across sessions.

---

## What Replay Consistency Means

A system is replay-consistent if:
1. The same artifact always produces the same `artifactHash`
2. A submitted anchor remains retrievable and verifiable at any future point
3. Re-running the pipeline does not alter or corrupt existing anchor records

---

## Replay Test 1 — Hash Generator

The same artifact was run through the hash generator three times across independent executions.

Artifact: `sample-artifact.json`

| Run | canonical_input (truncated) | artifact_hash |
|---|---|---|
| Run 1 | `{"application_state_root":"a3f1...` | `6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f` |
| Run 2 | `{"application_state_root":"a3f1...` | `6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f` |
| Run 3 (reversed field order) | `{"application_state_root":"a3f1...` | `6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f` |

All three runs: identical canonical input, identical hash. ✓

---

## Replay Test 2 — Full Pipeline Re-Run

The same `artifactHash` was submitted and verified in a new session (different `anchorId` due to timestamp, same `artifactHash` stored correctly).

### Submit (replay)
```
artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
parent_hash   :
anchor_id     : e72ce9604885abc5056920b410449ac46446ab124ed42e891efafa1a4c645ae9
```

### Verify (replay)
```
anchor_id            : e72ce9604885abc5056920b410449ac46446ab124ed42e891efafa1a4c645ae9
stored_artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
stored_parent_hash   :
artifact_hash_match  : true
parent_hash_match    : true
VERIFICATION PASSED
```

---

## Replay Consistency Rules

| Property | Behaviour |
|---|---|
| Same artifact → same hash | Always true — canonical JSON + SHA-256 is deterministic |
| Same artifact → same anchorId | False by design — timestamp ensures each submission is a distinct event |
| Submitted anchor → always retrievable | True — anchor store is append-only, records are never deleted |
| Re-running pipeline → no corruption | True — each run appends new records, does not modify existing ones |

---

## What Would Break Replay Consistency

| Cause | Effect |
|---|---|
| Changing canonical JSON rules (key order, whitespace) | Different hash for same artifact |
| Modifying anchor store records after submission | Verification would fail on re-check |
| Changing hash algorithm | All previously computed hashes become invalid |
| Adding fields to artifact structure | Different canonical input, different hash |

None of these conditions exist in the current system.

---

## Replay Consistency Result

| Test | Result |
|---|---|
| Hash generator produces identical output across 3 runs | ✓ |
| Reversed field order produces identical hash | ✓ |
| Re-submitted artifact stores correct `artifactHash` | ✓ |
| Re-verified anchor passes all checks | ✓ |
| Existing anchor records unaffected by new submissions | ✓ |

System is fully replay-consistent. The pipeline can be re-run at any time and will produce identical hash outputs for identical inputs.
