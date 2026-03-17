package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// StateRootArtifact defines the canonical L2 state root structure.
type StateRootArtifact struct {
	ApplicationStateRoot string `json:"application_state_root"`
	ProjectionLogRoot    string `json:"projection_log_root"`
	RegistrySnapshot     string `json:"registry_snapshot"`
	ReplayProofHash      string `json:"replay_proof_hash"`
}

// canonicalJSON serialises the artifact with sorted keys and no whitespace,
// guaranteeing deterministic output regardless of input field order.
func canonicalJSON(artifact StateRootArtifact) ([]byte, error) {
	// Build an ordered map so json.Marshal produces sorted keys.
	ordered := map[string]string{
		"application_state_root": artifact.ApplicationStateRoot,
		"projection_log_root":    artifact.ProjectionLogRoot,
		"registry_snapshot":      artifact.RegistrySnapshot,
		"replay_proof_hash":      artifact.ReplayProofHash,
	}

	// Sort keys explicitly to guarantee order.
	keys := make([]string, 0, len(ordered))
	for k := range ordered {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Manually build compact JSON with sorted keys.
	result := []byte("{")
	for i, k := range keys {
		keyBytes, _ := json.Marshal(k)
		valBytes, _ := json.Marshal(ordered[k])
		result = append(result, keyBytes...)
		result = append(result, ':')
		result = append(result, valBytes...)
		if i < len(keys)-1 {
			result = append(result, ',')
		}
	}
	result = append(result, '}')
	return result, nil
}

func hashArtifact(artifact StateRootArtifact) (string, []byte, error) {
	canonical, err := canonicalJSON(artifact)
	if err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256(canonical)
	return fmt.Sprintf("%x", sum), canonical, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: artifact-hash-generator <artifact.json>")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
		os.Exit(1)
	}

	var artifact StateRootArtifact
	if err := json.Unmarshal(data, &artifact); err != nil {
		fmt.Fprintf(os.Stderr, "error parsing artifact JSON: %v\n", err)
		os.Exit(1)
	}

	hash, canonical, err := hashArtifact(artifact)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error hashing artifact: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("canonical_input : %s\n", canonical)
	fmt.Printf("artifact_hash   : %s\n", hash)
}
