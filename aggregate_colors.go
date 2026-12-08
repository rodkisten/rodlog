package rodlog

import (
 "hash/fnv"
 "strings"
)

var originPalette = []string{"36", "35", "34", "96", "95", "94"}

func originColor(source string) string {
 h := fnv.New32a()
 _, _ = h.Write([]byte(source))
 return originPalette[int(h.Sum32()%uint32(len(originPalette)))]
}

func colorProgressLine(line, source, operation string, palette SemanticColors) string {
 color := semanticColor(palette.Info, "36")
 if _, ok := lifecycleEnds[operation]; ok { color = semanticColor(palette.Success, "32") }
 body := strings.TrimSuffix(line, "\n")
 if source != "" && strings.HasPrefix(body, source+" ") {
  return "\x1b["+originColor(source)+"m"+source+"\x1b[0m \x1b["+color+"m"+strings.TrimPrefix(body,source+" ")+"\x1b[0m\n"
 }
 return "\x1b["+color+"m"+body+"\x1b[0m\n"
}
