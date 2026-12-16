package rodlog

import (
 "strings"
 "github.com/charmbracelet/x/ansi"
)

func diffIndentGuide(guide string) string {
 if guide=="" {return ""}
 return "\x1b[38;2;65;73;87m"+guide+"\x1b[0m"
}

// Wrap only display code, keeping the patch marker on the first row.
func wrapDiffCode(prefix,guide,body string,width int,ending string) string {
 first:=prefix+diffIndentGuide(guide)
 if width<12 || width>1000 || ansi.StringWidth(first+body)<width {return first+body}
 columns:=ansi.StringWidth(first)
 if columns>=width/2 {return first+body}
 budget:=width-columns-1
 wrapped:=ansi.Hardwrap(body,budget,true)
 continuation:=" "+diffIndentGuide(guide)
 newline:="\n"
 if ending=="\r\n" {newline=ending}
 return first+strings.ReplaceAll(wrapped,"\n",newline+continuation)
}
