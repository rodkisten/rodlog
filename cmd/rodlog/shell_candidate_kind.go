package main

// CandidateKind describes the semantic role of a recovery candidate.
// The optional JSON field extends the existing v1 wire contract.
type CandidateKind string

const (
	CandidateCommand CandidateKind = "command"
	CandidateSubcommand CandidateKind = "subcommand"
	CandidateAlias CandidateKind = "alias"
	CandidateFlag CandidateKind = "flag"
	CandidateArgument CandidateKind = "argument"
	CandidateValue CandidateKind = "value"
)
