package rodlog

import (
 "regexp"
 "strings"
 "github.com/charmbracelet/x/ansi"
)

var rustSourceRow = regexp.MustCompile("^([ \\t]*[0-9]+[ \\t]*\\|[ \\t]?)(.*)$")

// prismSource highlights only source payloads and never modifies visible bytes.
func prismSource(line, language string, opts Options) string {
 if !opts.Color || ansiPattern.MatchString(line) { return line }
 body:=strings.TrimRight(line,"\r\n")
 ending:=line[len(body):]
 prefix:=""
 if language=="rust" {
  m:=rustSourceRow.FindStringSubmatch(body)
  if m==nil{return line}
  prefix,body=m[1],m[2]
 }
 if strings.TrimSpace(body)==""{return line}
 colored,err:=SyntaxHighlightWithTheme(body,language,opts.SyntaxTheme)
 if err!=nil || ansi.Strip(colored)!=body{return line}
 return prefix+colored+ending
}
