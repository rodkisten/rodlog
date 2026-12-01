package main

import (
	"encoding/json"
	"testing"
)

func TestCandidateKindWireCompatibility(t *testing.T) {
	var choice CommandChoice
	if err := json.Unmarshal([]byte(`{"name":"checkout","argv":["git","checkout"],"source":"help"}`), &choice); err != nil { t.Fatal(err) }
	if choice.Kind != "" || choice.Name != "checkout" { t.Fatalf("unexpected legacy choice: %+v",choice) }
	choice.Kind = CandidateSubcommand
	raw,err := json.Marshal(choice)
	if err != nil { t.Fatal(err) }
	var decoded CommandChoice
	if err := json.Unmarshal(raw,&decoded); err != nil || decoded.Kind != CandidateSubcommand { t.Fatalf("round trip: %+v %v",decoded,err) }
}
