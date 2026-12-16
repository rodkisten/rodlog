package rodlog

import (
 "encoding/json"
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestNestedJSONStringPresentation(t *testing.T) {
 input := "{\"value\":\"[{\\\"verified\\\":false,\\\"flags\\\":12}]\",\"other\":\"hello\"}\r\n"
 opts:=Options{Color:true}
 rendered,ok:=terminalJSON(input,opts,"render")
 plain:=ansi.Strip(rendered)
 if !ok || !strings.Contains(plain,"JSON · string") || !strings.Contains(plain,"\"verified\": false") {t.Fatal(plain)}
 pretty,_:=terminalJSON(input,opts,"pretty")
 if !json.Valid([]byte(ansi.Strip(pretty))) {t.Fatal(pretty)}
 raw,_:=terminalJSON(input,opts,"raw")
 if raw!=input {t.Fatal(raw)}
}
