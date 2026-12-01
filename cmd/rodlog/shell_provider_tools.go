package main

import "strings"

// Only fixed discovery invocations are allowed; never interpolate user input.
type toolInventoryProvider struct { tool string; args []string }
func (p toolInventoryProvider) command() (string, []string) { return p.tool,p.args }

func discoverToolChoices(tool string) []CommandChoice {
	var p toolInventoryProvider
	switch tool {
	case "go": p = toolInventoryProvider{"go", []string{"help"}}
	case "cargo": p = toolInventoryProvider{"cargo", []string{"--list"}}
	case "docker": p = toolInventoryProvider{"docker", []string{"--help"}}
	case "pnpm": p = toolInventoryProvider{"pnpm", []string{"--help"}}
	default: return nil
	}
	output, err := discoverInventory(p)
	if err != nil { return nil }
	return parseToolInventory(tool,string(output))
}

func parseToolInventory(tool, output string) []CommandChoice {
	if tool == "docker" || tool == "pnpm" {
		return parseHelpChoices(tool,output)
	}
	if tool != "go" && tool != "cargo" { return nil }
	var result []CommandChoice
	seen := map[string]bool{}
	active := false
	for _, raw := range strings.Split(output,"\n") {
		line := strings.TrimSpace(raw)
		if line == "The commands are:" || line == "Installed Commands:" {
			active = true
			continue
		}
		if line == "" { continue }
		if raw == strings.TrimLeft(raw," \t") { active = false; continue }
		if !active { continue }
		parts := helpColumns.Split(line,2)
		name := strings.TrimSpace(strings.SplitN(parts[0],",",2)[0])
		if !helpCommandName.MatchString(name) || seen[name] { continue }
		seen[name] = true
		choice := CommandChoice{Name:name,Argv:[]string{tool,name},Source:"help"}
		if len(parts)==2 { choice.Description = strings.TrimSpace(parts[1]) }
		result = append(result,choice)
		if len(result)>=256 { break }
	}
	return result
}
