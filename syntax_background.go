package rodlog

import (
	"regexp"
	"strconv"
	"strings"
)

var syntaxSGR = regexp.MustCompile("\\x1b\\[([0-9;]*)m")

// stripSyntaxBackground only processes generated syntax highlighting, not child output.
func stripSyntaxBackground(s string) string {
	return syntaxSGR.ReplaceAllStringFunc(s, func(seq string) string {
		params := strings.Split(seq[2:len(seq)-1], ";")
		kept := make([]string, 0, len(params))
		for i := 0; i < len(params); i++ {
			n, _ := strconv.Atoi(params[i])
			if n == 38 || n == 48 || n == 58 {
				end := i + 1
				if end < len(params) {
					switch params[end] {
					case "5":
						end = min(len(params), end+2)
					case "2":
						end = min(len(params), end+4)
					}
				}
				if n != 48 {
					kept = append(kept, params[i:end]...)
				}
				i = end-1
				continue
			}
			if n == 49 || (n >= 40 && n <= 47) || (n >= 100 && n <= 107) {
				continue
			}
			kept = append(kept, params[i])
		}
		if len(kept) == 0 {
			return ""
		}
		return "\x1b[" + strings.Join(kept, ";") + "m"
	})
}
