package ui

import (
	"regexp"
	"strings"
)

// TokenizeText recognizes conservative, context-independent data tokens.
// Explicit adapter roles take precedence over this free-text tokenizer.
var semanticTextPattern = regexp.MustCompile(`https?://[^\s<>"']+|(?:[A-Za-z]:[\\/]|\.{1,2}/|/|\b[A-Za-z0-9_.-]+/)[A-Za-z0-9_./\\-]+(?::[0-9]+(?::[0-9]+)?|\([0-9]+,[0-9]+\))?|\b[A-Za-z_][A-Za-z0-9_.-]*\.(?:tsx?|jsx?|go|rs|py|json|toml|ya?ml|md|css|html|prisma|sh|sql)(?::[0-9]+(?::[0-9]+)?|\([0-9]+,[0-9]+\))?\b|\b[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]+)?(?:Z|[+-][0-9]{2}:[0-9]{2})|\b[0-9]{4}-[0-9]{2}-[0-9]{2}\b|\b[0-9]{2}:[0-9]{2}:[0-9]{2}\b|\b[0-9]+(?:\.[0-9]+)?(?:ns|µs|us|ms|s|m|h)\b|\b[0-9]+(?:\.[0-9]+)?[ ](?:KiB|MiB|GiB|TiB|KB|MB|GB|B)\b|\bv?[0-9]+\.[0-9]+\.[0-9]+\b`)
var semanticDate = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
var semanticTime = regexp.MustCompile(`^[0-9]{2}:[0-9]{2}:[0-9]{2}$`)
var semanticVersion = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+$`)

var semanticFile = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*\.(?:tsx?|jsx?|go|rs|py|json|toml|ya?ml|md|css|html|prisma|sh|sql)(?::[0-9]+(?::[0-9]+)?|\([0-9]+,[0-9]+\))?package ui

import (
	"regexp"
	"strings"
)

// TokenizeText recognizes conservative, context-independent data tokens.
// Explicit adapter roles take precedence over this free-text tokenizer.
var semanticTextPattern = regexp.MustCompile(`https?://[^\s<>"']+|(?:[A-Za-z]:[\\/]|\.{1,2}/|/|\b[A-Za-z0-9_.-]+/)[A-Za-z0-9_./\\-]+(?::[0-9]+(?::[0-9]+)?|\([0-9]+,[0-9]+\))?|\b[A-Za-z_][A-Za-z0-9_.-]*\.(?:tsx?|jsx?|go|rs|py|json|toml|ya?ml|md|css|html|prisma|sh|sql)(?::[0-9]+(?::[0-9]+)?|\([0-9]+,[0-9]+\))?\b|\b[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]+)?(?:Z|[+-][0-9]{2}:[0-9]{2})|\b[0-9]{4}-[0-9]{2}-[0-9]{2}\b|\b[0-9]{2}:[0-9]{2}:[0-9]{2}\b|\b[0-9]+(?:\.[0-9]+)?(?:ns|µs|us|ms|s|m|h)\b|\b[0-9]+(?:\.[0-9]+)?[ ](?:KiB|MiB|GiB|TiB|KB|MB|GB|B)\b|\bv?[0-9]+\.[0-9]+\.[0-9]+\b`)
var semanticDate = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
var semanticTime = regexp.MustCompile(`^[0-9]{2}:[0-9]{2}:[0-9]{2}$`)
var semanticVersion = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+$`)

)

func TokenizeText(text string) []Span {
	if strings.ContainsRune(text, '\x1b') {
		return []Span{{Text: text, Role: Text}}
	}
	var spans []Span
	pos := 0
	for _, match := range semanticTextPattern.FindAllStringIndex(text, -1) {
		start, end := match[0], match[1]
		value := text[start:end]
		role := Duration
		switch {
		case strings.HasPrefix(value, "http"):
			role = URL
			value = strings.TrimRight(value, ".,;!?)]}")
			end = start + len(value)
		case strings.ContainsAny(value, "/\\") || semanticFile.MatchString(value):
			role = File
		case semanticDate.MatchString(value):
			role = Date
		case semanticTime.MatchString(value), strings.Contains(value, "T") && strings.Contains(value, ":"):
			role = Timestamp
		case strings.Contains(value, " "):
			role = Size
		case semanticVersion.MatchString(value):
			role = Version
		}
		if start > pos {
			spans = append(spans, Span{Text: text[pos:start], Role: Text})
		}
		spans = append(spans, Span{Text: value, Role: role})
		pos = end
	}
	if pos < len(text) {
		spans = append(spans, Span{Text: text[pos:], Role: Text})
	}
	return spans
}
