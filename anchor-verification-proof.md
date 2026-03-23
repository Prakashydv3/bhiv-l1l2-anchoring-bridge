# Anchor Verification Proof — BHIV Sovereign Blockchain

## Objective

Prove that the anchor verification engine correctly identifies passing and failing conditions across all verification scenarios, and that results are deterministic and reproducible.

---

## Verification Logic

The verifier performs two independent checks:

| Check | Logic |
|---|---|
| `artifact_hash_match` | `stored_artifact_hash == expectedArtifactHash` |
| `parent_hash_match` | `stored_parent_hash == expectedParentHash` |

Both checks must pass for `VERIFICATION PASSED`. Either failure produces `VERIFICATION FAILED` with exit code 1.

---

## Scenario 1 — Correct Hash and Parent (PASS)

Input:
```
anchorId             : 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81
expectedArtifactHash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
expectedParentHash   : (empty)
```

Output:
```
anchor_id            : 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81
stored_artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
stored_parent_hash   :
artifact_hash_match  : true
parent_hash_match    : true
VERIFICATION PASSED
exit code            : 0
```

---

## Scenario 2 — Wrong Artifact Hash (FAIL)

Input:
```
anchorId             : 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81
expectedArtifactHash : aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
expectedParentHash   : (empty)
```

Output:
```
anchor_id            : 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81
stored_artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
stored_parent_hash   :
artifact_hash_match  : false
parent_hash_match    : true
VERIFICATION FAILED
exit code            : 1
```

---

## Scenario 3 — Wrong Parent Hash (FAIL)

Input:
```
anchorId             : 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81
expectedArtifactHash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
expectedParentHash   : wrongparenthash
```

Output:
```
anchor_id            : 93a06b1c54ec2a5fa2020e15c520eaaf42837084e74ae8a1320221cde0f2bb81
stored_artifact_hash : 6dd40f3eb380a68e2e0be2fc86532298e8977f6cf5b09d0593a1e66f4fdc839f
stored_parent_hash   :
artifact_hash_match  : true
parent_hash_match    : false
VERIFICATION FAILED
exit code            : 1
```

---

## Scenario 4 — Non-Existent Anchor (FAIL)

Input:
```
anchorId : nonexistentanchorid
```

Output:
```
error: anchor not found: nonexistentanchorid
exit code : 1
```

---

## Verification Result Summary

| Scenario | artifact_hash_match | parent_hash_match | Result |
|---|---|---|---|
| Correct hash and parent | true | true | PASSED ✓ |
| Wrong artifact hash | false | true | FAILED ✓ |
| Wrong parent hash | true | false | FAILED ✓ |
| Non-existent anchor | — | — | FAILED ✓ |

All scenarios produce correct, deterministic, reproducible results. Verification engine confirmed operational.
