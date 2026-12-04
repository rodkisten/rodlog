package rodlog

import "testing"

func TestBuildSemanticRegression(t *testing.T) {
 cases:=[]struct{line,kind string;level Level;duration int64}{
 {"[orb-runner] {\"stage\":\"container_start\",\"argv\":[\"pnpm\",\"test\"]}","log.structured",Info,0},
 {"$ pnpm run typecheck && pnpm run build","command.displayed",Info,0},
 {" STEP  RodX CSS tokens","build.step",Info,0},
 {" PASS  No Solid module imports (891ms)","build.pass",Success,891},
 {" DONE  TypeScript (6.10s)","build.done",Success,6100},
 {" INFO  Debug formatting github (9.75s)","build.info",Info,9750},
 {" SUCCESS  in 7.27s","build.success",Success,0},
 {" FAIL  build (17ms)","build.fail",Error,17},
 }
 for _,c:=range cases {
  e:=ParseBuildEvent(c.line)
  if e==nil || e.Kind!=c.kind || e.Level!=c.level || e.DurationMs!=c.duration {t.Errorf("%q: %#v",c.line,e)}
  if Classify(c.line)!=c.level {t.Errorf("classification: %q",c.line)}
 }
}
func TestRolldownANSI(t *testing.T) {
 line:="\x1b[33m[MODULE_LEVEL_DIRECTIVE]\x1b[0m The semantics of the module level directive may not be preserved"
 d:=ParseDiagnostic(Auto,line)
 if d==nil || d.Tool!=Rolldown || d.Level!=Warning || d.Code!="MODULE_LEVEL_DIRECTIVE" {t.Fatalf("%#v",d)}
 if Detect(line)!=Rolldown || Classify(line)!=Warning {t.Fatal("incorrect detection")}
}
