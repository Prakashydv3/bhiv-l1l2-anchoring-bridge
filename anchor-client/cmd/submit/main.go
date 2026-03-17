package main

import (
	"fmt"
	"os"

	"anchor-client/contract"
)

// anchor-submit-client
// Usage: go run ./cmd/submit <artifactHash> [parentHash]
// Submits an artifact hash to the L1 anchor contract and returns the anchorId.
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: submit <artifactHash> [parentHash]")
		os.Exit(1)
	}

	artifactHash := os.Args[1]
	parentHash := ""
	if len(os.Args) >= 3 {
		parentHash = os.Args[2]
	}

	anchorID, err := contract.CreateAnchor(artifactHash, parentHash)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("artifact_hash : %s\n", artifactHash)
	fmt.Printf("parent_hash   : %s\n", parentHash)
	fmt.Printf("anchor_id     : %s\n", anchorID)
}
