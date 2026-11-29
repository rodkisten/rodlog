 inside strings is untouched.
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

	var out strings.Builder
	cursor := 0
	for _, span := range spans {
		if span.Start < cursor || span.Start < 0 || span.End > len(source) {
			continue
		}
		out.WriteString(source[cursor:span.Start])
		out.WriteString(styleShellSemantic(source[span.Start:span.End], span.Kind, opts))
		cursor = span.End
	}
	out.WriteString(source[cursor:])
	return out.String()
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

	// A few CLIs use a first positional noun as their effective subcommand.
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
		return wrapANSI("1;"+semanticColor(opts.SemanticColors.Info, "36"), text)
	case shellSemanticAction:
		return wrapANSI("1;"+semanticColor(opts.SemanticColors.Success, "32"), text)
	case shellSemanticFlag:
		return wrapANSI(semanticColor(opts.SemanticColors.Code, "35"), text)
	case shellSemanticOperator:
		return wrapANSI("1;"+semanticColor(opts.SemanticColors.Code, "35"), text)
	default:
		return text
	}
}
