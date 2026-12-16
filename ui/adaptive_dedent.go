package ui

import "strings"

// CommonTabIndent finds the shared leading tab margin of nonblank patch
// records. Mixed indentation is deliberately not inferred.
func CommonTabIndent(records []string) int {
 minimum:=-1
 size:=0
 for _,record:=range records {
  size+=len(record)
  if size>65536 || len(record)==0 || !strings.ContainsRune(" +-",rune(record[0])) {return 0}
  code:=record[1:]
  if strings.TrimSpace(code)=="" {continue}
  count:=len(code)-len(strings.TrimLeft(code,"\t"))
  if minimum<0 || count<minimum {minimum=count}
 }
 if minimum<0 {return 0}
 return minimum
}

// DedentPatchRecord preserves the patch marker and removes only shared tabs.
func DedentPatchRecord(record string, levels int) string {
 if levels<=0 || len(record)==0 || !strings.ContainsRune(" +-",rune(record[0])) {return record}
 code:=record[1:]
 count:=len(code)-len(strings.TrimLeft(code,"\t"))
 if count<levels {return record}
 return record[:1]+code[levels:]
}
