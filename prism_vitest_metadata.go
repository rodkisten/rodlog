package rodlog

import (
	"regexp"
	"strings"
	"github.com/rodkisten/rodlog/ui"
)

var vitestMetadataCount = regexp.MustCompile(`\b[0-9]+ (?:tests?|passed|failed|skipped|todo)\b`)

func vitestMetadata(value string) []ui.Span {
	var spans []ui.Span
	pos := 0
	for _, loc := range vitestMetadataCount.FindAllStringIndex(value,-1) {
		spans=append(spans,ui.TokenizeText(value[pos:loc[0]])...)
		token:=value[loc[0]:loc[1]]
		role:=ui.Number
		switch {
		case strings.HasSuffix(token," passed"): role=ui.Success
		case strings.HasSuffix(token," failed"): role=ui.Error
		case strings.HasSuffix(token," skipped"),strings.HasSuffix(token," todo"): role=ui.Warning
		}
		spans=append(spans,ui.Span{Text:token,Role:role})
		pos=loc[1]
	}
	return append(spans,ui.TokenizeText(value[pos:])...)
}
