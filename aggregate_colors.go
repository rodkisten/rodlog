package rodlog

import (
 "hash/fnv"
 "github.com/rodkisten/rodlog/ui"
 "strings"
)



func originColor(source string) string {
 h := fnv.New32a()
 _, _ = h.Write([]byte(source))
 return defaultProgressOriginColors[int(h.Sum32()%uint32(len(defaultProgressOriginColors)))]
}

func colorProgressLine(line, source, operation string, palette SemanticColors) string {
 role := ui.Info
 if _, ok := lifecycleEnds[operation]; ok { role = ui.Success }
 terminal := prismTerminal(palette, true)
 if source != "" && strings.HasPrefix(line, source+" ") {
  terminal.Palette[ui.Accent] = progressOriginColor(source, palette)
  return terminal.Render(ui.ProgressLine(source, strings.TrimPrefix(line,source+" "),role))
 }
 return terminal.Render(ui.ProgressLine("",line,role))
}

 // progressOriginColor prioritizes exact source overrides over deterministic defaults.
func progressOriginColor(source string, palette SemanticColors) string {
 if value := palette.OriginColors[source]; value != "" { return value }
 if value := palette.OriginColors[strings.ToUpper(source)]; value != "" { return value }
 return originColor(source)
}
