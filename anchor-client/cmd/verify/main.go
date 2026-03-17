package main

import (
	"fmt"
	"os"

	"anchor-client/contract"
)

// anchor-verifier
// Usage: go run ./cmd/verify <anchorId> <expectedArtifactHash> [expectedParentHash]
// Retrieves an anchor from the contract store and verifies hash and lineage.
func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: verify <anchorId> <expectedArtifactHash> [expectedParentHash]")
		os.Exit(1)
	}

	anchorID := os.Args[1]
	expectedArtifactHash := os.Args[2]
	expectedParentHash := ""
	if len(os.Args) >= 4 {
		expectedParentHash = os.Args[3]
	}

	anchor, err := contract.GetAnchor(anchorID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("anchor_id            : %s\n", anchor.AnchorID)
	fmt.Printf("stored_artifact_hash : %s\n", anchor.ArtifactHash)
	fmt.Printf("stored_parent_hash   : %s\n", anchor.ParentHash)

	artifactOK := anchor.ArtifactHash == expectedArtifactHash
	parentOK := anchor.ParentHash == expectedParentHash

	fmt.Printf("artifact_hash_match  : %v\n", artifactOK)
	fmt.Printf("parent_hash_match    : %v\n", parentOK)

	if !artifactOK || !parentOK {
		fmt.Fprintln(os.Stderr, "VERIFICATION FAILED")
		os.Exit(1)
	}

	fmt.Println("VERIFICATION PASSED")
}
