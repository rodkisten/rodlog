package rodlog

import (
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

// composeTerminalLine selects exactly one renderer after the stream safety gate.
func (s *TerminalStream) composeTerminalLine(line string) string {
	width := 48
	if s.Width != nil {
		width = s.Width()
	}
	opts := Options{Color: true, SemanticColors: s.Colors, ViewportWidth: width}
	if !s.NoPill && s.Width != nil {
		if rendered, ok := terminalSectionContext(line, width, prismOriginPalette(opts), s.sectionOrigin); ok {
			s.inGitDiff = false
			upper := strings.ToUpper(line)
			s.sectionOrigin = terminalContextOrigin(strings.Trim(upper, "=━ \r\n"), s.sectionOrigin)
			s.sectionTool = Tool("")
			s.sectionTests = strings.Contains(upper, "TESTS") && s.sectionOrigin != ui.Rust
			if strings.Contains(upper, "CLOUDFLARE") {
				s.sectionTool = Tool("wrangler")
			}
			if strings.Contains(upper, "DEPENDENCIES") {
				s.sectionTool = PNPM
			}
			ending := "\n"
			if strings.HasSuffix(line, "\r\n") {
				ending = "\r\n"
			}
			return ending + wrapTerminalSemantic(rendered, width)
		}
	}
	if rendered, ok := terminalGitStat(line, opts); ok {
		return rendered
	}
	if rendered, ok := s.terminalGitDiff(line, opts); ok {
		return rendered
	}
	if rendered, ok := terminalDownloadLine(line, opts); ok {
		return rendered
	}
	if rendered, ok := terminalPollLine(line, opts); ok {
		return rendered
	}
	if rendered, ok := terminalRustSummary(line, opts); ok {
		return wrapTerminalSemantic(rendered, width)
	}
	s.detectTerminalTool(line)
	if rendered, ok := terminalShellCommand(line, opts); ok {
		return wrapTerminalSemantic(rendered, width)
	}
	if !s.NoPill {
		if rendered, ok := s.terminalWarning(line); ok {
			return wrapTerminalSemantic(rendered, width)
		}
	}
	if rendered, ok := terminalTypeScriptDiagnostic(line, s.Colors); ok {
		return wrapTerminalSemantic(rendered, width)
	}
	if rendered, ok := terminalJSON(line, opts, terminalJSONMode()); ok {
		return rendered
	}
	if rendered, ok := terminalBuildResult(line, opts); ok {
		return wrapTerminalSemantic(rendered, width)
	}
	if s.sectionTool == Tool("wrangler") {
		if rendered, ok := terminalCloudflareDeploy(line, opts); ok {
			return wrapTerminalSemantic(rendered, width)
		}
	}
	if s.sectionTests {
		if rendered, ok := renderPrismVitestResult(line, opts); ok {
			return wrapTerminalSemantic(rendered, width)
		}
	}
	if s.sectionTool == PNPM {
		if rendered, ok := renderPrismPackages(line, PNPM, opts); ok {
			return wrapTerminalSemantic(rendered, width)
		}
	}
	if rendered, ok := terminalMetadataLine(line, opts); ok {
		return wrapTerminalSemantic(rendered, width)
	}
	return highlightTerminalLine(line, s.Colors)
}
