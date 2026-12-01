package main

// documentedChoices provides a small curated fallback, not a runtime inventory.
func documentedChoices(tool string) []CommandChoice {
	catalog := map[string][][2]string{
		"git": {{"status", "Show working tree status"}, {"diff", "Show changes"}, {"log", "Show commit history"}, {"branch", "List or manage branches"}, {"commit", "Record changes"}, {"fetch", "Download remote refs"}, {"checkout", "Switch branches or restore files"}, {"switch", "Switch branches"}, {"restore", "Restore working tree files"}, {"pull", "Fetch and integrate changes"}, {"push", "Update remote refs"}, {"stash", "Save local changes"}, {"cherry-pick", "Apply selected commits"}, {"rebase", "Reapply commits"}, {"merge", "Join development histories"}},
		"docker": {{"build", "Build an image"}, {"run", "Create and run a container"}, {"ps", "List containers"}, {"images", "List images"}, {"logs", "Show container logs"}, {"inspect", "Show object details"}},
		"cargo": {{"build", "Compile the package"}, {"check", "Check compilation"}, {"test", "Run tests"}, {"run", "Run a binary"}, {"doc", "Build documentation"}, {"clippy", "Lint Rust code (if installed)"}},
		"pnpm": {{"install", "Install dependencies"}, {"add", "Add dependencies"}, {"remove", "Remove dependencies"}, {"run", "Run a package script"}, {"list", "List dependencies"}, {"exec", "Run a command"}},
		"go": {{"build", "Compile packages"}, {"test", "Run tests"}, {"run", "Compile and run"}, {"fmt", "Format Go source"}, {"vet", "Report suspicious code"}, {"mod", "Manage modules"}},
	}
	var result []CommandChoice
	for _, entry := range catalog[tool] {
		result = append(result, CommandChoice{Name: entry[0], Description: entry[1], Argv: []string{tool, entry[0]}, Source: "curated reference"})
	}
	return result
}
