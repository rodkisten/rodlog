package rodlog

import (
 "fmt"
 "time"

 "github.com/rodkisten/rodlog/ui"
)

// ExecutionReport describes the observed subprocess outcome, not log severity.
func ExecutionReport(opts Options, code int, elapsed time.Duration) string {
 role,label := ui.Success,"PASS"
 if code != 0 { role,label = ui.Error,"FAIL" }
 terminal := prismTerminal(opts.SemanticColors,opts.Color)
 return "\n"+terminal.StatusBadge(label,role)+" "+terminal.Render(ui.Line(ui.Result,ui.Text,ui.Span{Text:fmt.Sprintf("Process exited %d",code)},ui.Span{Text:" · "+elapsed.Round(time.Millisecond).String()+"\n",Role:ui.Muted}))
}
