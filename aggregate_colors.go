package rodlog

import (
 "hash/fnv"
 "github.com/rodkisten/rodlog/ui"
 "strings"
)

var originPalette = []string{"36", "35", "34", "96", "95", "94"}

func originColor(source string) string {
 h := fnv.New32a()
 _, _ = h.Write([]byte(source))
 return originPalette[int(h.Sum32()%uint32(len(originPalette)))]
}

func colorProgressLine(line, source, operation string, palette SemanticColors) string {
 role := ui.Info
 if _, ok := lifecycleEnds[operation]; ok { role = ui.Success }
 terminal := prismTerminal(palette, true)
 if source != "" && strings.HasPrefix(line, source+" ") {
  terminal.Palette[ui.Accent] = originColor(source)
  return terminal.Render(ui.ProgressLine(source, strings.TrimPrefix(line,source+" "),role))
 }
 return terminal.Render(ui.ProgressLine("",line,role))
}
