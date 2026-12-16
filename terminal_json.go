package rodlog

import (
 "bytes"
 "encoding/json"
 "os"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

// terminalJSON applies one policy to complete JSON objects and arrays.
func terminalJSON(line string, opts Options, mode string) (string,bool) {
 return terminalJSONDepth(line,opts,mode,0)
}

func terminalJSONDepth(line string, opts Options, mode string, depth int) (string,bool) {
 clean:=strings.TrimRight(line,"\r\n")
 trimmed:=strings.TrimSpace(clean)
 if len(trimmed)==0 || (trimmed[0]!='{' && trimmed[0]!='[') || !json.Valid([]byte(trimmed)) {return line,false}
 if mode=="raw" {return line,true}
 if mode!="pretty" && mode!="nested" {
  if rendered,ok:=terminalStructuredEvent(line,opts);ok{return rendered,true}
  if rendered,ok:=terminalDaemonLog(line,opts);ok{return rendered,true}
 }
 var buf bytes.Buffer
 if json.Indent(&buf,[]byte(trimmed),"","  ")!=nil{return line,false}
 // Keep JSON lexemes intact, including escaped strings and numeric precision.
 var out strings.Builder
 b:=buf.String()
 field := ""
 for i:=0;i<len(b); {
  start:=i
  role:=ui.Text
  switch b[i] {
  case '"':
   i++
   for i<len(b) {if b[i]=='\\' {i+=2;continue}; if b[i]=='"' {i++;break};i++}
   role=ui.Success
   var decoded string
   if strings.HasPrefix(strings.TrimSpace(b[i:]),":"){
    role=ui.Info
    field=""
    _=json.Unmarshal([]byte(b[start:i]),&field)
   }else{
    if json.Unmarshal([]byte(b[start:i]),&decoded)==nil{
     role=jsonFieldRole(field,decoded,ui.Success)
     if mode!="pretty" && opts.Color && depth<4 && len(decoded)<=65536 {
      nested:=strings.TrimSpace(decoded)
      if len(nested)>0 && (nested[0]=='{' || nested[0]=='[') && json.Valid([]byte(nested)) {
       // Render only for display; pretty and raw retain the original string.
       if expanded,ok:=terminalJSONDepth(nested,opts,"nested",depth+1);ok {
        lineStart:=strings.LastIndex(b[:start],"\n")+1
        indent:=b[lineStart:start]
        indent=indent[:len(indent)-len(strings.TrimLeft(indent," "))]
        out.WriteString(prismLogText(opts,"⟪ JSON · string ⟫",ui.Warning))
        out.WriteString("\n"+indent+"  "+strings.ReplaceAll(expanded,"\n","\n"+indent+"  "))
        field=""
        continue
       }
      }
     }
    }
    field=""
   }
  default:
   if strings.ContainsRune("-0123456789tfn",rune(b[i])) {
    for i<len(b)&&!strings.ContainsRune(",]} \r\n\t",rune(b[i])){i++}
    role=jsonFieldRole(field,b[start:i],ui.Number)
    field=""
   }else{
    if b[i]=='{' || b[i]=='[' || b[i]=='}' || b[i]==']' || b[i]==',' {field=""}
    i++
   }
  }
  out.WriteString(prismLogText(opts,b[start:i],role))
 }
 rendered:=out.String()
 ending:=line[len(clean):]
 if ending=="\r\n"{rendered=strings.ReplaceAll(rendered,"\n","\r\n")}
 return rendered+ending,true
}

func terminalJSONMode() string {return strings.ToLower(strings.TrimSpace(os.Getenv("RODLOG_JSON_MODE")))}
