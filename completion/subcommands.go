package completion

import "bytes"

// scanSubcommands accepts standalone quoted name:description completion entries.
// These are hints, not proof of a tool's runtime command set.
func scanSubcommands(line []byte, out map[string]string) {
	if len(line) < 4 || (line[0] != '\'' && line[0] != '"') {
		return
	}
	quote := line[0]
	end := bytes.IndexByte(line[1:], quote)
	if end < 0 {
		return
	}
	entry := line[1 : end+1]
	name, description, ok := bytes.Cut(entry, []byte(":"))
	if !ok || len(description) == 0 || len(name) == 0 || len(name) > 64 || !asciiLetter(name[0]) {
		return
	}
	for _, b := range name {
		if !asciiLetter(b) && !(b >= '0' && b <= '9') && b != '-' && b != '_' {
			return
		}
	}
	if _, exists := out[string(name)]; !exists {
		out[string(name)] = string(description)
	}
}
