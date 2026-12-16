package ui

import "strings"

// AdaptiveIndent compresses leading tabs for display only, retaining levels.
// Spaces are preserved because their indentation unit may be language-specific.
func AdaptiveIndent(source string, width int) string {
 if width<=0 {return source}
 unit:=4
 if width<80 {unit=2} else if width<120 {unit=3}
 end:=0
 for end<len(source) && (source[end]==' ' || source[end]=='\t') {end++}
 return strings.ReplaceAll(source[:end],"\t",strings.Repeat(" ",unit))+source[end:]
}
