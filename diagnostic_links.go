package rodlog

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func diagnosticCount(n int, noun string) string {
	if n != 1 {
		switch noun {
		case "quick fix":
			noun = "quick fixes"
		case "dependency":
			noun = "dependencies"
		case "property":
			noun = "properties"
		case "entry":
			noun = "entries"
		default:
			noun += "s"
		}
	}
	return fmt.Sprintf("%d %s", n, noun)
}

func osc8Link(targetURL, label string) string {
	label = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, label)
	if strings.IndexFunc(targetURL, unicode.IsControl) >= 0 {
		return label
	}
	return "\x1b]8;;" + targetURL + "\x1b\\" + label + "\x1b]8;;\x1b\\"
}

func fileHyperlink(file string, line, column int, opts Options) string {
	return fileHyperlinkLabel(file, file, line, column, opts)
}

func fileHyperlinkLabel(file, label string, line, column int, opts Options) string {
	if label == "" {
		label = file
	}
	label = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, label)
	if line > 0 {
		label += fmt.Sprintf(":%d", line)
		if column > 0 {
			label += fmt.Sprintf(":%d", column)
		}
	}
	if !opts.Links || file == "" || strings.IndexFunc(file, unicode.IsControl) >= 0 {
		return label
	}

	abs, err := filepath.Abs(file)
	if err != nil {
		return label
	}
	if _, err = os.Stat(abs); err != nil {
		return label
	}

	slashPath := filepath.ToSlash(abs)
	col := max(1, column)

	switch strings.ToLower(strings.TrimSpace(opts.LinkEditor)) {
	case "vscode", "cursor", "zed", "windsurf":
		u := url.URL{
			Scheme: strings.ToLower(strings.TrimSpace(opts.LinkEditor)),
			Host:   "file",
			Path:   slashPath,
		}
		if line > 0 {
			u.Path += fmt.Sprintf(":%d:%d", line, col)
		}
		return osc8Link(u.String(), label)

	case "subl", "sublime":
		fileURL := (&url.URL{Scheme: "file", Path: slashPath}).String()
		target := "subl://open?url=" + url.QueryEscape(fileURL)
		if line > 0 {
			target += fmt.Sprintf("&line=%d&column=%d", line, col)
		}
		return osc8Link(target, label)

	case "idea", "goland", "webstorm", "pycharm":
		product := strings.ToLower(strings.TrimSpace(opts.LinkEditor))
		loc := slashPath
		if line > 0 {
			loc += fmt.Sprintf(":%d:%d", line, col)
		}
		target := fmt.Sprintf("jetbrains://%s/navigate/reference?project=&path=%s", product, url.QueryEscape(loc))
		return osc8Link(target, label)

	default:
		u := url.URL{
			Scheme: "file",
			Path:   slashPath,
		}
		u.Host, _ = os.Hostname()
		return osc8Link(u.String(), label)
	}
}

func diagnosticBlockSeparator(d *Diagnostic, opts Options) string {
	if d == nil {
		return ""
	}
	// Keep diagnostic boundaries visually quiet. Severity already belongs to the
	// badge, so the separator uses the theme's muted color and responsive width.
	return renderResponsiveDivider(opts, "") + "\n"
}

func diagnosticDocURL(tool Tool, code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return ""
	}

	switch tool {
	case TypeScript:
		if len(code) <= 2 || !strings.HasPrefix(code, "TS") || strings.Trim(code[2:], "0123456789") != "" {
			return ""
		}
		switch code {
		case "TS2322", "TS2345", "TS2339", "TS2741", "TS2739", "TS2353":
			return "https://www.typescriptlang.org/docs/handbook/2/objects.html"
		case "TS18048", "TS18047", "TS2532", "TS2531":
			return "https://www.typescriptlang.org/docs/handbook/2/narrowing.html"
		case "TS2349", "TS2554", "TS2769", "TS7006":
			return "https://www.typescriptlang.org/docs/handbook/2/functions.html"
		case "TS2307", "TS2305", "TS2614", "TS1259", "TS2792":
			return "https://www.typescriptlang.org/docs/handbook/modules/reference.html"
		default:
			return "https://github.com/microsoft/TypeScript/search?q=" + url.QueryEscape(code) + "&type=issues"
		}

	case Rust:
		if len(code) == 5 && strings.HasPrefix(code, "E") && strings.Trim(code[1:], "0123456789") == "" {
			return "https://doc.rust-lang.org/error_codes/" + code + ".html"
		}

	case Tool("eslint"):
		switch {
		case strings.HasPrefix(code, "@typescript-eslint/"):
			rule := strings.TrimPrefix(code, "@typescript-eslint/")
			return "https://typescript-eslint.io/rules/" + url.PathEscape(rule)
		case strings.HasPrefix(code, "react-hooks/"):
			return "https://react.dev/reference/rules/rules-of-hooks"
		case strings.HasPrefix(code, "prettier/"):
			return "https://github.com/prettier/eslint-plugin-prettier"
		case !strings.Contains(code, "/"):
			return "https://eslint.org/docs/latest/rules/" + url.PathEscape(code)
		}

	case Tool("node"):
		if strings.HasPrefix(code, "ERR_") || strings.HasPrefix(code, "E") {
			return "https://nodejs.org/api/errors.html#" + strings.ToLower(code)
		}

	case PNPM:
		if strings.HasPrefix(code, "ERR_PNPM_") {
			return "https://pnpm.io/errors#" + strings.ToLower(code)
		}

	case NPM:
		if strings.HasPrefix(code, "E") {
			return "https://docs.npmjs.com/cli/v10/using-npm/logging"
		}

	case Tool("python"), Tool("pytest"):
		if strings.HasSuffix(code, "Error") || strings.HasSuffix(code, "Warning") {
			return "https://docs.python.org/3/library/exceptions.html#" + url.PathEscape(code)
		}
		if tool == Tool("pytest") {
			return "https://docs.pytest.org/en/stable/reference/exit-codes.html"
		}

	case Tool("prettier"):
		return "https://prettier.io/docs/en/cli.html#exit-codes"

	case Tool("terraform"):
		return "https://developer.hashicorp.com/terraform/language"

	case Wrangler:
		return "https://developers.cloudflare.com/workers/wrangler/commands/"

	case Tool("gh"):
		return "https://cli.github.com/manual/"

	case GCloud:
		return "https://cloud.google.com/sdk/gcloud/reference"

	case Docker:
		return "https://docs.docker.com/reference/dockerfile/"

	case GoCompiler:
		return "https://go.dev/ref/spec"

	case Vitest:
		return "https://vitest.dev/api/expect.html"

	case NodeTest:
		return "https://nodejs.org/api/test.html"
	}

	return ""
}

func replaceDiagnosticCodeLink(rendered string, d *Diagnostic) string {
	if d == nil {
		return rendered
	}
	docURL := diagnosticDocURL(d.Tool, d.Code)
	if docURL == "" {
		return rendered
	}
	for _, token := range []string{"[" + d.Code + "]", "(" + d.Code + ")"} {
		if strings.Contains(rendered, token) {
			return strings.Replace(rendered, token, osc8Link(docURL, token), 1)
		}
	}
	return rendered
}

func replaceDiagnosticLocationLink(rendered string, d *Diagnostic, opts Options) string {
	if d == nil || d.File == "" {
		return rendered
	}
	label := formatDiagnosticLocation(d)
	displayFile := d.DisplayFile
	if displayFile == "" {
		displayFile = d.File
	}
	link := fileHyperlinkLabel(d.File, displayFile, d.Line, d.Column, opts)
	if label == link {
		return rendered
	}
	return strings.Replace(rendered, label, link, 1)
}

func renderLinkedDiagnostic(d *Diagnostic, opts Options) []byte {
	icons := resolveDiagnosticIcons(opts.DiagnosticIcons, !opts.ASCIISymbols)
	raw := renderDiagnosticWithDetail(d, opts.SemanticColors, icons, opts.SyntaxTheme, opts.Detail)
	if d == nil {
		return raw
	}

	raw = append([]byte(diagnosticBlockSeparator(d, opts)), raw...)
	if !opts.Links {
		return raw
	}

	rendered := replaceDiagnosticCodeLink(string(raw), d)
	rendered = replaceDiagnosticLocationLink(rendered, d, opts)
	for _, related := range d.Related {
		rendered = replaceDiagnosticLocationLink(rendered, related, opts)
	}

	return []byte(rendered)
}
