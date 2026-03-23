// Package contract simulates the L1 anchor contract as an in-process store.
// In production this is replaced by a real on-chain contract call.
package contract

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// Anchor represents a single committed anchor record.
type Anchor struct {
	AnchorID     string `json:"anchor_id"`
	ArtifactHash string `json:"artifact_hash"`
	ParentHash   string `json:"parent_hash"`
	Timestamp    int64  `json:"timestamp"`
}

const storeFile = "anchors.json"

func load() ([]Anchor, error) {
	data, err := os.ReadFile(storeFile)
	if errors.Is(err, os.ErrNotExist) {
		return []Anchor{}, nil
	}
	if err != nil {
		return nil, err
	}
	var anchors []Anchor
	return anchors, json.Unmarshal(data, &anchors)
}

func save(anchors []Anchor) error {
	data, err := json.MarshalIndent(anchors, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(storeFile, data, 0644)
}

// CreateAnchor stores a new anchor and returns its anchorId.
// anchorId = SHA-256(artifactHash:parentHash:timestamp)
func CreateAnchor(artifactHash, parentHash string) (string, error) {
	anchors, err := load()
	if err != nil {
		return "", err
	}
	ts := time.Now().UnixNano()
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%d", artifactHash, parentHash, ts)))
	anchorID := fmt.Sprintf("%x", sum)
	anchors = append(anchors, Anchor{
		AnchorID:     anchorID,
		ArtifactHash: artifactHash,
		ParentHash:   parentHash,
		Timestamp:    ts,
	})
	return anchorID, save(anchors)
}

// GetAnchor retrieves an anchor by anchorId.
func GetAnchor(anchorID string) (*Anchor, error) {
	anchors, err := load()
	if err != nil {
		return nil, err
	}
	for _, a := range anchors {
		if a.AnchorID == anchorID {
			return &a, nil
		}
	}
	return nil, fmt.Errorf("anchor not found: %s", anchorID)
}
