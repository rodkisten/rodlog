package rodlog

import (
	"regexp"
	"strings"
)

var terminalWranglerBanner = regexp.MustCompile(`^\s*⛅\x{FE0F}?\s+wrangler [0-9]+\.[0-9]+\.[0-9]+(?:\s.*)?$`)
var terminalPNPMScope = regexp.MustCompile(`^Scope: all [0-9]+ workspace projects?$`)
var terminalVitestBanner = regexp.MustCompile(`^\s*RUN\s+v[0-9]+\.[0-9]+\.[0-9]+\s+.+$`)

// Recognize strong tool signatures only. Never infer a tool from a generic
// success message or a dependency-looking line alone.
func (s *TerminalStream) detectTerminalTool(line string) {
	clean := strings.TrimRight(line, "\r\n")
	switch {
	case terminalWranglerBanner.MatchString(clean):
		s.sectionTool, s.sectionTests = Tool("wrangler"), false
	case terminalPNPMScope.MatchString(clean), packageProgress.MatchString(clean):
		s.sectionTool, s.sectionTests = PNPM, false
	case terminalVitestBanner.MatchString(clean):
		s.sectionTool, s.sectionTests = Tool(""), true
	case strings.HasPrefix(clean, "$ "):
		s.sectionTool, s.sectionTests = Tool(""), false
	}
}
