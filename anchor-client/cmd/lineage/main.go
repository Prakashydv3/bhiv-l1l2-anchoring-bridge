package main

import (
	"encoding/json"
	"fmt"
	"os"

	"anchor-client/contract"
)

// anchor-lineage
// Usage: go run ./cmd/lineage <anchorId> [anchorId2 anchorId3 ...]
// Walks a sequence of anchorIds and validates parent linkage between each.
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: lineage <anchorId> [anchorId2 ...]")
		os.Exit(1)
	}

	ids := os.Args[1:]
	type result struct {
		Position    int    `json:"position"`
		AnchorID    string `json:"anchor_id"`
		ArtifactHash string `json:"artifact_hash"`
		ParentHash  string `json:"parent_hash"`
		LinkValid   bool   `json:"link_valid"`
		Error       string `json:"error,omitempty"`
	}

	results := make([]result, 0, len(ids))
	broken := false

	for i, id := range ids {
		anchor, err := contract.GetAnchor(id)
		if err != nil {
			results = append(results, result{
				Position: i + 1,
				AnchorID: id,
				Error:    err.Error(),
				LinkValid: false,
			})
			broken = true
			continue
		}

		linkValid := true
		if i > 0 {
			// Parent of current anchor must equal the anchorId of the previous anchor.
			linkValid = anchor.ParentHash == ids[i-1]
		}

		if !linkValid {
			broken = true
		}

		results = append(results, result{
			Position:    i + 1,
			AnchorID:    anchor.AnchorID,
			ArtifactHash: anchor.ArtifactHash,
			ParentHash:  anchor.ParentHash,
			LinkValid:   linkValid,
		})
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(results)

	if broken {
		fmt.Fprintln(os.Stderr, "LINEAGE BROKEN")
		os.Exit(1)
	}
	fmt.Println("LINEAGE INTACT")
}
