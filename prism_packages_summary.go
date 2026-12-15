package rodlog

import (
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

func pnpmSummarySpans(value string) []ui.Span {
 const prefix = "Done"
 if !strings.HasPrefix(value,prefix+" ") { return ui.TokenizeText(value) }
 return append([]ui.Span{{Text:prefix,Role:ui.Success}},ui.TokenizeText(value[len(prefix):])...)
}
