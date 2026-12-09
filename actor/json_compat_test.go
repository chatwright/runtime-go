package actor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	jsonv1 "encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"chatwright.dev/runtime/observe"
)

func TestActorJSONLegacyCompatibility(t *testing.T) {
	prompt := Prompt{
		GoalID:    "g1",
		GoalTitle: "Goal <1>&",
		TaskID:    "t1",
		Observation: observe.Observation{
			Sequence: 3,
		},
	}
	gotKey, err := promptKey("cfg<v1>", prompt)
	if err != nil {
		t.Fatalf("promptKey: %v", err)
	}
	canonical, err := jsonv1.Marshal(prompt)
	if err != nil {
		t.Fatalf("legacy marshal prompt: %v", err)
	}
	sum := sha256.Sum256(append([]byte("cfg<v1>\x00"), canonical...))
	wantKey := hex.EncodeToString(sum[:])
	if gotKey != wantKey {
		t.Fatalf("promptKey = %q, want legacy %q", gotKey, wantKey)
	}

	cost := 0.25
	cassette := &Cassette{
		ProviderConfig: "cfg<v1>",
		Entries: []CassetteEntry{
			{
				Key:           gotKey,
				PromptSummary: "summary & <1>",
				Proposal:      Proposal{Kind: ProposeSendText, Text: "hi", Rationale: "r"},
				Usage:         Usage{Model: "m", InputTokens: 5, OutputTokens: 2, Latency: 1250 * time.Millisecond, Cost: &cost},
			},
		},
	}
	path := filepath.Join(t.TempDir(), "cassette.json")
	if err := cassette.Save(path); err != nil {
		t.Fatalf("Cassette.Save: %v", err)
	}
	gotBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	wantBytes, err := jsonv1.MarshalIndent(cassette, "", "  ")
	if err != nil {
		t.Fatalf("legacy marshal cassette: %v", err)
	}
	wantBytes = append(wantBytes, '\n')
	if !bytes.Equal(gotBytes, wantBytes) {
		t.Fatalf("cassette bytes changed:\ngot:\n%s\nwant:\n%s", gotBytes, wantBytes)
	}
	loaded, err := LoadCassette(path)
	if err != nil {
		t.Fatalf("LoadCassette: %v", err)
	}
	if !reflect.DeepEqual(loaded, cassette) {
		t.Fatalf("LoadCassette mismatch: got %+v, want %+v", loaded, cassette)
	}
}
