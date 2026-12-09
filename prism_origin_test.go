package rodlog

import (
 "testing"
 "github.com/rodkisten/rodlog/ui"
)

func TestPrismOriginResolver(t *testing.T){
 for tool,want:=range map[Tool]ui.Origin{GoCompiler:ui.Go,Rust:ui.Rust,TypeScript:ui.TSC,PNPM:ui.PNPM,NPM:ui.NPM,Docker:ui.Docker,Vitest:ui.Vitest,NodeTest:ui.NodeJS,Auto:ui.Generic,Generic:ui.Generic,Tool("unknown"):ui.Generic}{
  if got:=prismOrigin(tool);got!=want{t.Fatalf("%s: %s != %s",tool,got,want)}
 }
 if got:=prismEventOrigin(Event{Tool:Docker,Diagnostic:&Diagnostic{Tool:TypeScript}});got!=ui.TSC{t.Fatal(got)}
 if got:=prismEventOrigin(Event{Tool:PNPM,Diagnostic:&Diagnostic{Tool:Generic}});got!=ui.PNPM{t.Fatal(got)}
}
