// Package matching ranks command-line corrections without executing candidates.
package matching

import (
 "math"
 "strings"
 "unicode"
)

// Candidate contains optional contextual signals; all weights are deterministic.
// Frequency is opt-in and never collected from shell history.
type Candidate struct {
 Name string
 Context float64 // 0..1: source confidence / applicability
 Frequency float64 // 0..1: caller-provided, never inferred
}

type Result struct {
 Name string
 Score float64
 Distance int
}

// Score implements a conservative hybrid: weighted Damerau-Levenshtein
// (40%), prefix (20%), context (20%), keyboard (10%) and frequency (10%).
// Missing optional signals are neutral, not falsely treated as observed.
func Score(query string, candidate Candidate) Result {
 a,b:=[]rune(strings.ToLower(query)),[]rune(strings.ToLower(candidate.Name))
 if len(a)==0||len(b)==0||len(a)>128||len(b)>128{return Result{Name:candidate.Name,Distance:max(len(a),len(b))}}
 distance:=DamerauLevenshtein(query,candidate.Name)
 n:=float64(max(len(a),len(b)))
 similarity:=math.Max(0,1-float64(distance)/n)
 prefix:=0
 for prefix<len(a)&&prefix<len(b)&&a[prefix]==b[prefix]{prefix++}
 prefixScore:=float64(prefix)/n
 // Nearby substitutions receive a small bounded bonus without defeating edit distance.
 keyboard:=keyboardSimilarity(a,b)
 context:=clamp(candidate.Context)
 frequency:=clamp(candidate.Frequency)
 score:=.40*similarity+.20*prefixScore+.20*context+.10*keyboard+.10*frequency
 if strings.EqualFold(query,candidate.Name){score=1}
 return Result{Name:candidate.Name,Score:score,Distance:distance}
}

func clamp(v float64)float64{
 if math.IsNaN(v)||v<0{return 0}
 if v>1{return 1}
 return v
}

// DamerauLevenshtein computes unrestricted Damerau distance, including
// insertions, deletions, substitutions and adjacent transpositions.
func DamerauLevenshtein(a,b string)int{
 x,y:=[]rune(strings.ToLower(a)),[]rune(strings.ToLower(b))
 n,m:=len(x),len(y)
 if n==0{return m};if m==0{return n}
 inf:=n+m
 d:=make([][]int,n+2)
 cells:=make([]int,(n+2)*(m+2))
 for i:=range d{d[i]=cells[i*(m+2):(i+1)*(m+2)]}
 d[0][0]=inf
 for i:=0;i<=n;i++{d[i+1][0]=inf;d[i+1][1]=i}
 for j:=0;j<=m;j++{d[0][j+1]=inf;d[1][j+1]=j}
 last:=make(map[rune]int,n)
 for i:=1;i<=n;i++{
  match:=0
  for j:=1;j<=m;j++{
   prev:=last[y[j-1]]
   prevInRow:=match
   cost:=1
   if x[i-1]==y[j-1]{cost=0;match=j}
   d[i+1][j+1]=min(d[i][j]+cost,d[i+1][j]+1,d[i][j+1]+1,d[prev][prevInRow]+(i-prev-1)+1+(j-prevInRow-1))
  }
  last[x[i-1]]=i
 }
 return d[n+1][m+1]
}

// keyboardSimilarity recognizes the proximity of a single wrong QWERTY key.
// It deliberately never reads the user's keyboard settings.
func keyboardSimilarity(a,b []rune)float64{
 if len(a)!=len(b)||len(a)==0{return 0}
 different:=0
 for i:=range a{
  if a[i]==b[i]{continue}
  different++
  if different>1||!neighbors(a[i],b[i]){return 0}
 }
 if different==1{return 1}
 return 0
}
func neighbors(a,b rune)bool{
 rows:=[]string{"qwertyuiop","asdfghjkl","zxcvbnm"}
 var ar,ac,br,bc int
 foundA,foundB:=false,false
 for r,row:=range rows{
  for c,ch:=range row{
   if ch==unicode.ToLower(a){ar,ac,foundA=r,c,true}
   if ch==unicode.ToLower(b){br,bc,foundB=r,c,true}
  }
 }
 return foundA&&foundB&&abs(ar-br)<=1&&abs(ac-bc)<=1
}
func abs(n int)int{if n<0{return -n};return n}
