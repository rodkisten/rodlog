package rodlog

import (
 "fmt"
 "regexp"
 "strconv"
 "strings"
)

var diffRGB = regexp.MustCompile("\\x1b\\[([0-9;]*)m")

func diffDimRGB(r,g,b int) string {
 return fmt.Sprintf("\x1b[38;2;%d;%d;%dm",(r*48+13*52)/100,(g*48+22*52)/100,(b*48+33*52)/100)
}

func diffIndexed(n int) string {
 if n<0 || n>255 {return diffDimRGB(220,220,220)}
 if n>=232 {v:=8+(n-232)*10;return diffDimRGB(v,v,v)}
 if n>=16 {n-=16; levels:=[]int{0,95,135,175,215,255};return diffDimRGB(levels[n/36],levels[n/6%6],levels[n%6])}
 colors:=[16][3]int{{0,0,0},{205,49,49},{13,188,121},{229,229,16},{36,114,200},{188,63,188},{17,168,205},{229,229,229},{102,102,102},{241,76,76},{35,209,139},{245,245,67},{59,142,234},{214,112,214},{41,184,219},{255,255,255}}
 c:=colors[n];return diffDimRGB(c[0],c[1],c[2])
}

// Normalize foreground SGR colors and restore dim default after resets.
func faintDiffSyntax(body string) string {
 fallback:=diffDimRGB(220,220,220)
 return fallback+diffRGB.ReplaceAllStringFunc(body,func(seq string) string {
  parts:=strings.Split(diffRGB.FindStringSubmatch(seq)[1],";")
  var out strings.Builder
  for i:=0;i<len(parts);i++ {
   n,err:=strconv.Atoi(parts[i]);if parts[i]=="" {n=0;err=nil}
   if err!=nil {continue}
   switch {
   case n==38 && i+4<len(parts) && parts[i+1]=="2":
    r,_:=strconv.Atoi(parts[i+2]);g,_:=strconv.Atoi(parts[i+3]);b,_:=strconv.Atoi(parts[i+4]);out.WriteString(diffDimRGB(r,g,b));i+=4
   case n==38 && i+2<len(parts) && parts[i+1]=="5":
    v,_:=strconv.Atoi(parts[i+2]);out.WriteString(diffIndexed(v));i+=2
   case n==48 && i+4<len(parts) && parts[i+1]=="2":
    out.WriteString("\x1b["+strings.Join(parts[i:i+5],";")+"m");i+=4
   case n==48 && i+2<len(parts) && parts[i+1]=="5":
    out.WriteString("\x1b["+strings.Join(parts[i:i+3],";")+"m");i+=2
   case n>=30 && n<=37:out.WriteString(diffIndexed(n-30))
   case n>=90 && n<=97:out.WriteString(diffIndexed(n-90+8))
   case n==0:out.WriteString("\x1b[0m"+fallback)
   case n==39:out.WriteString(fallback)
   case n==1: // suppress bold on deleted text
   default:out.WriteString(fmt.Sprintf("\x1b[%dm",n))
   }
  }
  return out.String()
 })+"\x1b[0m"
}
