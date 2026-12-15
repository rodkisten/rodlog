package rodlog

import (
 "encoding/json"
 "sort"
 "strings"
 "time"
 "github.com/rodkisten/rodlog/ui"
)

func terminalDaemonLog(line string, opts Options) (string,bool) {
 clean:=strings.TrimRight(line,"\r\n")
 var fields map[string]json.RawMessage
 if json.Unmarshal([]byte(clean), &fields)!=nil {return line,false}
 values:=map[string]string{}
 for k,v:=range fields {
  var value string
  if json.Unmarshal(v,&value)!=nil || string(v)=="null" {return line,false}
  if !plainTerminalText([]byte(k)) || !plainTerminalText([]byte(value)) || strings.ContainsAny(k+value,"\r\n\t") {return line,false}
  values[k]=value
 }
 if values["msg"]=="" || values["caller"]=="" {return line,false}
 if _,err:=time.Parse(time.RFC3339Nano,values["ts"]);err!=nil{return line,false}
 level:=Level("info")
 switch values["level"] {
 case "info","debug":
 case "warn","warning":level=Warning
 case "error","fatal","panic":level=Error
 default:return line,false
 }
 entry:=prismLogEntry{Time:values["ts"],Status:strings.ToUpper(values["level"]),Message:values["msg"],Level:level}
 out:=strings.TrimRight(renderPrismLogEntry(entry,opts),"\r\n")
 out+="\n  "+prismLogText(opts,values["caller"],ui.File)
 keys:=[]string{}
 for k:=range values {switch k {case "ts","level","msg","caller":default:keys=append(keys,k)}}
 sort.Strings(keys)
 for _,k:=range keys {
  value:=values[k]
  if value=="" {value="\"\""}
  out+="\n  "+prismLogText(opts,k+": ",ui.Muted)+prismTerminal(opts.SemanticColors,opts.Color).Render(ui.Line(ui.Result,ui.Text,ui.TokenizeField(k,value)...))
 }
 ending:=line[len(clean):]
 if ending=="\r\n"{out=strings.ReplaceAll(out,"\n","\r\n")}
 return out+ending,true
}
