package rodlog

import "testing"

func TestAnalyzeLineSharedContext(t *testing.T) {
 event:=AnalyzeLine("[worker] PASS compilation (17ms)",Auto,Generic)
 if event.Semantic==nil || event.Semantic.Namespace!="worker" || event.Level!=Success {t.Fatalf("%#v",event)}
 event=AnalyzeLine("src/app.ts(1,2): error TS2322: incompatible type",Auto,Generic)
 if event.Tool!=TypeScript || event.Diagnostic==nil || event.Level!=Error {t.Fatalf("%#v",event)}
 event=AnalyzeLine("continuation",Auto,event.Tool)
 if event.Tool!=TypeScript {t.Fatalf("%#v",event)}
}
