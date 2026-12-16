package rodlog

import (
 "fmt"
 "regexp"
 "strconv"
)

var diffRGB = regexp.MustCompile("\\x1b\\[38;2;([0-9]+);([0-9]+);([0-9]+)m")

// Blend foreground colors toward the dark terminal background, independently
// of terminal support for SGR faint. Keep syntax hues and source text intact.
func faintDiffSyntax(body string) string {
 return diffRGB.ReplaceAllStringFunc(body,func(sequence string) string {
  m:=diffRGB.FindStringSubmatch(sequence)
  bg:=[]int{13,22,33}
  rgb:=make([]int,3)
  for i:=range rgb {
   v,err:=strconv.Atoi(m[i+1])
   if err!=nil || v>255 {return sequence}
   rgb[i]=(v*48+bg[i]*52)/100
  }
  return fmt.Sprintf("\x1b[38;2;%d;%d;%dm",rgb[0],rgb[1],rgb[2])
 })
}
