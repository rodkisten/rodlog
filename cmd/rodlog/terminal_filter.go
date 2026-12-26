package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/rodkisten/rodlog"
	"github.com/rodkisten/rodlog/internal/recall"
)

// runTerminalFilter is a fail-open terminal transport, not the rich log parser.
func runTerminalFilter(args []string, stdin io.Reader, stdout io.Writer) int {
	if len(args) == 1 && (args[0] == "--check" || args[0] == "--check-pill" || args[0] == "--check-pty-v2" || args[0] == "--check-step-v1") {
		return 0
	}
	if len(args) != 0 {
		return 2
	}
	raw := os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" || os.Getenv("RODLOG_MODE") == "raw" || os.Getenv("RODLOG_COLOR") == "never"
	marker := os.Getenv("RODLOG_TERMINAL_MARKER")
	if raw && marker == "" {
		_, err := io.Copy(stdout, stdin)
		if err != nil {
			return 1
		}
		return 0
	}
	remote := os.Getenv("RODLOG_GIT_REMOTE")
	if remote == "" && !raw && os.Getenv("RODLOG_LINKS") != "0" {
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
		if data, err := exec.CommandContext(ctx, "git", "config", "--get", "remote.origin.url").Output(); err == nil {
			remote = strings.TrimSpace(string(data))
		}
		cancel()
	}
	configPath, _ := findConfigPath(nil)
	projectConfig, _ := loadConfig(configPath)
	directory, _ := os.Getwd()

	stream := rodlog.TerminalStream{
		ProjectConfig:    projectConfig.Project,
		Projects:         projectConfig.Projects,
		ProjectDirectory: directory,
		GitRemote:        remote,
		NoCommitLinks:    os.Getenv("RODLOG_LINKS") == "0",
		Colors:           terminalColors(),
		Marker:           marker,
		NoColor:          raw,
		NoPill:           os.Getenv("RODLOG_TERMINAL_PILL") == "0",
		Width:            func() int { return terminalFilterColumns(stdout) },
	}
	if marker != "" &&
		os.Getenv("RODLOG_RECALL") != "0" {

		socket := os.Getenv(recall.SocketEnv)

		if socket != "" {
			session := recall.New(
				recall.DefaultMaxBytes,
			)

			server, err := recall.Listen(
				socket,
				session,
			)

			if err == nil {
				stream.Recall = session
				defer server.Close()
			}
		}
	}

	shadow := startControlShadow(marker)
	defer shadow.Close()
	copyStream := stream.Copy
	if os.Getenv("RODLOG_TERMINAL_ACTIVITY") != "0" && marker != "" && !raw {
		if file, ok := stdout.(*os.File); ok {
			if info, err := file.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
				copyStream = stream.CopyWithActivity
			}
		}
	}
	if err := copyStream(stdout, stdin); err != nil {
		return 1
	}
	return 0
}

func terminalColors() rodlog.SemanticColors {
	path, _ := findConfigPath(nil)
	config, _ := loadConfig(path)
	theme, err := rodlog.ResolveTheme(env("RODLOG_THEME", fallback(config.Theme, "tokyo-night")))
	if err != nil {
		theme, _ = rodlog.ResolveTheme("tokyo-night")
	}
	colors := theme.Semantic
	palette, err := rodlog.ResolvePalette(config.Palette)
	if err != nil {
		palette = rodlog.NamedPalette{}
	}
	for _, pair := range []struct {
		dst   *string
		value string
	}{
		{&colors.Error, env("RODLOG_SEMANTIC_ERROR", config.Semantic.Error)},
		{&colors.Warning, env("RODLOG_SEMANTIC_WARNING", config.Semantic.Warning)},
		{&colors.Success, env("RODLOG_SEMANTIC_SUCCESS", config.Semantic.Success)},
		{&colors.Info, env("RODLOG_SEMANTIC_INFO", config.Semantic.Info)},
		{&colors.Muted, env("RODLOG_SEMANTIC_MUTED", config.Semantic.Muted)},
		{&colors.Code, env("RODLOG_SEMANTIC_CODE", config.Semantic.Code)},
		{&colors.Location, env("RODLOG_SEMANTIC_LOCATION", config.Semantic.Location)},
	} {
		if pair.value != "" {
			if value, err := palette.ResolveColor(pair.value); err == nil {
				*pair.dst = value
			}
		}
	}
	if normalized, err := rodlog.ParseSemanticColors(colors); err == nil {
		return normalized
	}
	return rodlog.SemanticColors{}
}
