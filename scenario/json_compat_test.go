package scenario

import (
	jsonv1 "encoding/json"
	"testing"
)

func TestScenarioUnknownMemberLegacyCompatibility(t *testing.T) {
	doc := []byte(`{"format":"` + FormatV1 + `","schemaVersion":1,"id":"s1","version":"1.0","title":"Test","unknownExtra":true}`)
	_, report, err := Parse(doc)
	if err == nil {
		t.Fatal("Parse(unknownExtra) = nil error, want unknown-member rejection")
	}
	foundUnknown := false
	for _, issue := range report.Errors() {
		if issue.Code == "unknown-member" {
			foundUnknown = true
		}
	}
	if !foundUnknown {
		t.Fatalf("expected unknown-member issue, got %+v", report.Errors())
	}

	var rawInput InputDecl
	rawBytes := []byte(`{"name":"x","default":{"a":1}}`)
	if err := jsonv1.Unmarshal(rawBytes, &rawInput); err != nil {
		t.Fatalf("legacy unmarshal InputDecl: %v", err)
	}
	if string(rawInput.Default) != `{"a":1}` {
		t.Fatalf("InputDecl.Default = %q, want {\"a\":1}", rawInput.Default)
	}
}
