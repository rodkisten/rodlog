package rodlog

import (
	"sort"
	"github.com/rodkisten/rodlog/ui"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

type shellSemanticKind int

const (
	shellSemanticValue shellSemanticKind = iota
	shellSemanticCommand
	shellSemanticAction
	shellSemanticFlag
	shellSemanticOperator
)

type shellSemanticSpan struct {
	Start    int
	End      int
	Kind     shellSemanticKind
	Priority int
}

// highlightShellCommandAST applies semantic shell colors from the parsed AST.
// It never evaluates expansions or executes shell code. Chroma remains a
// graceful fallback for incomplete shell fragments that cannot be parsed.
type shellExecutionNode struct {
	Connector string
	Source    string
}

// shellExecutionPlan turns a shell expression into the logical commands the
// user actually wrote. Binary operators such as &&, || and | become edges
// between sibling command nodes; flags and arguments remain inside their
// owning command. This prevents responsive wrapping from inventing fake AST
// children such as "--prod /bundle".
func shellExecutionPlan(source string) ([]shellExecutionNode, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return nil, nil
	}

	parser := syntax.NewParser(
		syntax.Variant(syntax.LangBash),
		syntax.KeepComments(true),
	)
	file, err := parser.Parse(strings.NewReader(source), "rodlog-command-layout")
	if err != nil {
		return nil, err
	}

	nodes := make([]shellExecutionNode, 0, len(file.Stmts)+1)

	var appendStmt func(stmt *syntax.Stmt, connector string)
	appendStmt = func(stmt *syntax.Stmt, connector string) {
		if stmt == nil || stmt.Cmd == nil {
			return
		}

		if binary, ok := stmt.Cmd.(*syntax.BinaryCmd); ok {
			appendStmt(binary.X, connector)
			appendStmt(binary.Y, binary.Op.String())
			return
		}

		start := int(stmt.Pos().Offset())
		end := int(stmt.End().Offset())
		if start < 0 || end <= start || end > len(source) {
			return
		}

		fragment := strings.TrimSpace(source[start:end])
		if fragment == "" {
			return
		}

		nodes = append(nodes, shellExecutionNode{
			Connector: strings.TrimSpace(connector),
			Source:    fragment,
		})
	}

	for index, stmt := range file.Stmts {
		connector := ""
		if index > 0 {
			connector = ";"
		}
		appendStmt(stmt, connector)
	}

	return nodes, nil
}

func highlightShellCommandAST(source string, opts Options) string {
	source = strings.TrimSpace(source)
	if source == "" {
		return ""
	}

	parser := syntax.NewParser(
		syntax.Variant(syntax.LangBash),
		syntax.KeepComments(true),
	)
	file, err := parser.Parse(strings.NewReader(source), "rodlog-command")
	if err != nil {
		if highlighted, highlightErr := SyntaxHighlightWithTheme(source, "bash", opts.SyntaxTheme); highlightErr == nil {
			return strings.TrimRight(highlighted, "\r\n")
		}
		return source
	}

	spans := make([]shellSemanticSpan, 0, 16)
	syntax.Walk(file, func(node syntax.Node) bool {
		call, ok := node.(*syntax.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}

		commandName, _ := literalShellWord(call.Args[0])
		for index, word := range call.Args {
			start, end, ok := shellNodeOffsets(source, word)
			if !ok || end <= start {
				continue
			}

			literal, literalOK := literalShellWord(word)
			kind := shellSemanticValue
			priority := 10

			switch {
			case index == 0:
				kind = shellSemanticCommand
				priority = 40
			case literalOK && strings.HasPrefix(literal, "-"):
				kind = shellSemanticFlag
				priority = 30
			case literalOK && isShellAction(commandName, literal):
				kind = shellSemanticAction
				priority = 35
			default:
				continue
			}

			spans = append(spans, shellSemanticSpan{
				Start: start, End: end, Kind: kind, Priority: priority,
			})
		}
		return true
	})

	// Operators are punctuation rather than CallExpr words. Scan them
	// independently while respecting quotes, so quoted operators stay literal.
	spans = append(spans, shellOperatorSpans(source)...)
	if len(spans) == 0 {
		return source
	}

	sort.SliceStable(spans, func(i, j int) bool {
		if spans[i].Start != spans[j].Start {
			return spans[i].Start < spans[j].Start
		}
		return spans[i].Priority > spans[j].Priority
	})
	spans = collapseShellSpans(spans)

	parts := make([]ui.Span, 0, len(spans)*2+1)
	cursor := 0
	for _, span := range spans {
		if span.Start < cursor || span.Start < 0 || span.End > len(source) {
			continue
		}
		parts = append(parts, ui.Span{Text:source[cursor:span.Start], Role:ui.Text}, ui.Span{Text:source[span.Start:span.End], Role:shellPrismRole(span.Kind)})
		cursor = span.End
	}
	parts = append(parts, ui.Span{Text:source[cursor:], Role:ui.Text})
	return shellPrismTerminal(opts).Render(ui.CommandLine(parts...))
}

func shellNodeOffsets(source string, node syntax.Node) (int, int, bool) {
	if node == nil {
		return 0, 0, false
	}
	start, ok := shellPositionOffset(source, int(node.Pos().Line()), int(node.Pos().Col()))
	if !ok {
		return 0, 0, false
	}
	end, ok := shellPositionOffset(source, int(node.End().Line()), int(node.End().Col()))
	if !ok {
		return 0, 0, false
	}
	return start, end, true
}

func shellPositionOffset(source string, line, column int) (int, bool) {
	if line < 1 || column < 1 {
		return 0, false
	}
	currentLine := 1
	lineStart := 0
	for i := 0; i < len(source) && currentLine < line; i++ {
		if source[i] == '\n' {
			currentLine++
			lineStart = i + 1
		}
	}
	if currentLine != line {
		return 0, false
	}
	offset := lineStart + column - 1
	if offset < 0 || offset > len(source) {
		return 0, false
	}
	return offset, true
}

func isShellAction(command, value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "install", "add", "update", "upgrade", "build", "deploy", "test", "run",
		"exec", "lint", "check", "typecheck", "dev", "start", "ci", "publish",
		"services", "functions", "jobs", "migrate", "generate":
		return true
	}

	switch strings.ToLower(command) {
	case "git":
		switch value {
		case "clone", "pull", "push", "fetch", "checkout", "switch", "status", "commit", "merge", "rebase":
			return true
		}
	case "docker":
		switch value {
		case "build", "run", "compose", "pull", "push", "exec", "logs":
			return true
		}
	}
	return false
}

func shellOperatorSpans(source string) []shellSemanticSpan {
	var spans []shellSemanticSpan
	quote := byte(0)
	escaped := false

	for i := 0; i < len(source); {
		ch := source[i]
		if escaped {
			escaped = false
			i++
			continue
		}
		if ch == '\\' && quote != '\'' {
			escaped = true
			i++
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			i++
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			i++
			continue
		}

		length := 0
		for _, operator := range []string{"&&", "||", ">>", "<<", "2>", "1>", "|", ";", ">", "<"} {
			if strings.HasPrefix(source[i:], operator) {
				length = len(operator)
				break
			}
		}
		if length == 0 {
			i++
			continue
		}

		spans = append(spans, shellSemanticSpan{
			Start: i, End: i + length, Kind: shellSemanticOperator, Priority: 50,
		})
		i += length
	}
	return spans
}

func collapseShellSpans(spans []shellSemanticSpan) []shellSemanticSpan {
	if len(spans) < 2 {
		return spans
	}
	result := make([]shellSemanticSpan, 0, len(spans))
	for _, span := range spans {
		if span.Start >= span.End {
			continue
		}
		if len(result) == 0 {
			result = append(result, span)
			continue
		}
		last := result[len(result)-1]
		if span.Start < last.End {
			if span.Priority > last.Priority {
				result[len(result)-1] = span
			}
			continue
		}
		result = append(result, span)
	}
	return result
}

func styleShellSemantic(text string, kind shellSemanticKind, opts Options) string {
	switch kind {
	case shellSemanticCommand:
		return wrapANSI(ui.Style(ui.Bold, opts.SemanticColors.Style(RoleInfo)), text)
	case shellSemanticAction:
		return wrapANSI(ui.Style(ui.Bold, opts.SemanticColors.Style(RoleSuccess)), text)
	case shellSemanticFlag:
		return wrapANSI(opts.SemanticColors.Style(RoleCode), text)
	case shellSemanticOperator:
		return wrapANSI(ui.Style(ui.Bold, opts.SemanticColors.Style(RoleCode)), text)
	default:
		return text
	}
}

func shellPrismRole(kind shellSemanticKind) ui.Role {
 switch kind {
 case shellSemanticCommand: return ui.Primary
 case shellSemanticAction: return ui.Success
 case shellSemanticFlag: return ui.Accent
 case shellSemanticOperator: return ui.Flag
 default: return ui.Text
 }
}

func shellPrismTerminal(opts Options) ui.Terminal {
 terminal := prismTerminal(opts.SemanticColors,true)
 terminal.Palette[ui.Primary] = "1;"+terminal.Palette[ui.Primary]
 terminal.Palette[ui.Success] = "1;"+terminal.Palette[ui.Success]
 terminal.Palette[ui.Flag] = "1;"+terminal.Palette[ui.Accent]
 return terminal
}
