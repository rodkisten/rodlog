package ui

import "strings"

func adaptiveIndentUnit(width int) int {
 if width<80 {return 2}
 if width<120 {return 3}
 return 4
}

// AdaptiveIndent compresses leading tabs for display only.
func AdaptiveIndent(source string, width int) string {
 if width<=0 {return source}
 end:=0
 for end<len(source) && (source[end]==' ' || source[end]=='\t') {end++}
 return strings.ReplaceAll(source[:end],"\t",strings.Repeat(" ",adaptiveIndentUnit(width)))+source[end:]
}

// AdaptiveIndentGuides returns a display gutter and untouched code separately.
func AdaptiveIndentGuides(source string,width int)(string,string) {
 if width<=0 {return "",source}
 var gutter strings.Builder
 end:=0
 for end<len(source) {
  switch source[end] {
  case '\t': gutter.WriteString("│"+strings.Repeat(" ",adaptiveIndentUnit(width)-1))
  case ' ': gutter.WriteByte(' ')
  default:return gutter.String(),source[end:]
  }
  end++
 }
 return gutter.String(),source[end:]
}
