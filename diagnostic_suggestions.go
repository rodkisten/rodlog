package rodlog

import "strings"

type suggestionRule struct {
	any        []string // matches if ANY substring is present
	all        []string // matches only if ALL substrings are present
	suggestion string
}

func (r suggestionRule) matches(lowerMsg string) bool {
	if len(r.all) > 0 {
		for _, sub := range r.all {
			if !strings.Contains(lowerMsg, sub) {
				return false
			}
		}
		if len(r.any) == 0 {
			return true
		}
	}
	for _, sub := range r.any {
		if strings.Contains(lowerMsg, sub) {
			return true
		}
	}
	return false
}

var codeSuggestions = map[string]string{
	// TypeScript: Modules & Imports
	"TS2307": "Check the import path, installed dependencies, and tsconfig paths.",
	"TS2305": "Verify the exported member name in the target module.",
	"TS2614": "Check whether the module uses a default export or a named export.",
	"TS1259": "Enable esModuleInterop in tsconfig.json or use a namespace import (* as).",
	"TS2792": "Check moduleResolution in tsconfig.json (e.g. bundler, node16, nodenext).",

	// TypeScript: Types & Assignments
	"TS2322": "Compare the expected and actual types at the highlighted assignment.",
	"TS2345": "Check the argument types passed into this function call.",
	"TS2741": "Add the missing required property to the object literal or type.",
	"TS2739": "Provide all missing required properties listed in the error.",
	"TS2353": "Remove the unknown property or update the target interface/type.",
	"TS2352": "Narrow the value first or cast through unknown if the conversion is intentional.",

	// TypeScript: Properties, Calls & Indexing
	"TS2339": "Verify that the property exists on this type or narrow a union type first.",
	"TS2551": "Check the property spelling; a similar name exists on this type.",
	"TS2349": "Ensure the value is callable and not a union containing non-function types.",
	"TS2554": "Adjust the number of arguments to match the function signature.",
	"TS2769": "Check the arguments against the available function overloads.",
	"TS7053": "Index the object with a valid key type or add an index signature.",

	// TypeScript: Nullability & Initialization
	"TS18048": "Check for undefined before accessing this value.",
	"TS18047": "Check for null before accessing this value.",
	"TS2532":  "Guard against undefined with optional chaining (?.) or an if check.",
	"TS2531":  "Guard against null with optional chaining (?.) or an if check.",
	"TS2454":  "Assign a value to the variable before reading it.",
	"TS2564":  "Initialize the class property in its declaration or inside the constructor.",

	// TypeScript: Implicit Any & Unused Code
	"TS7006": "Add an explicit parameter type or enable contextual typing.",
	"TS7031": "Add a type annotation to the destructured binding pattern.",
	"TS7016": "Install the @types/* package or add a custom .d.ts declaration.",
	"TS6133": "Remove the unused declaration or use it intentionally.",
	"TS6196": "Remove the unused interface or type alias, or export it.",

	// TypeScript: Async, JSX & Scope
	"TS2774": "Check whether you meant to call the function instead of testing its existence.",
	"TS1308": "Mark the enclosing function as async before using await.",
	"TS2786": "Ensure the component returns a valid JSX element or update React types.",
	"TS2304": "Import the missing symbol, declare it, or include the right lib in tsconfig.",
	"TS2552": "Check the identifier spelling; it may be a typo.",
	"TS2451": "Rename the duplicate block-scoped variable or wrap it in its own block.",

	// Rust Compiler
	"E0277": "Implement the required trait or use a type that already satisfies it.",
	"E0308": "Align the expression type with the expected type or convert it explicitly.",
	"E0382": "Borrow the value (&) instead of moving it, or clone it if ownership is needed.",
	"E0412": "Import the missing type or check its spelling and generic parameters.",
	"E0425": "Check the variable or function name in scope and add any missing import.",
	"E0432": "Verify the crate dependency in Cargo.toml and check the module path.",
	"E0433": "Import the missing module or crate path with use.",
	"E0499": "End the first mutable borrow before taking a second mutable reference.",
	"E0502": "Finish using the immutable reference before mutably borrowing the value.",
	"E0596": "Declare the binding as mut before taking a mutable reference.",
	"E0597": "Ensure the borrowed value lives at least as long as the reference.",
	"E0599": "Import the trait defining this method or check the receiver type.",

	// PNPM
	"ERR_PNPM_OUTDATED_LOCKFILE":        "Run pnpm install locally and commit the updated pnpm-lock.yaml.",
	"ERR_PNPM_NO_MATCHING_VERSION":      "Check the package name and available versions on the registry.",
	"ERR_PNPM_PEER_DEP_ISSUES":          "Install or align the required peer dependency versions.",
	"ERR_PNPM_FETCH_404":                "Verify the package name, version, and configured registry URL.",
	"ERR_PNPM_FETCH_401":                "Check your registry authentication token in .npmrc.",
	"ERR_PNPM_RECURSIVE_RUN_FIRST_FAIL": "Inspect the failing workspace package output above.",

	// Node.js Runtime Codes
	"ERR_MODULE_NOT_FOUND":       "Check the import path, file extension (.js/.mjs), and installed packages.",
	"MODULE_NOT_FOUND":           "Verify the module path or install the missing dependency.",
	"ERR_UNKNOWN_FILE_EXTENSION": "Check the file extension or set \"type\": \"module\" in package.json.",
	"ERR_REQUIRE_ESM":            "Use dynamic import() instead of require() for ES modules.",
	"EADDRINUSE":                 "Stop the process using that port or configure a different port.",
	"ECONNREFUSED":               "Ensure the target service is running and listening on the expected host/port.",
	"ENOENT":                     "Verify that the file or directory path exists.",

	// ESLint Common Rule IDs
	"no-unused-vars":                     "Remove the unused variable, or use an ignored naming pattern if configured.",
	"@typescript-eslint/no-unused-vars":  "Remove the unused variable, or use an ignored naming pattern if configured.",
	"@typescript-eslint/no-explicit-any": "Replace any with a specific type or unknown.",
	"no-undef":                           "Import or declare the variable, or configure globals in ESLint.",
	"react-hooks/exhaustive-deps":        "Include all referenced values in the hook dependency array or memoize them.",
	"react-hooks/rules-of-hooks":         "Call hooks only at the top level of a React function component or custom hook.",
	"import/no-unresolved":               "Check the import path and ESLint TypeScript/Node resolver settings.",
	"prettier/prettier":                  "Run Prettier to format the file according to project rules.",
}

var toolSuggestionRules = map[Tool][]suggestionRule{
	Tool("python"): {
		{
			any:        []string{"modulenotfounderror", "no module named"},
			suggestion: "Activate the right virtual environment or install the missing package.",
		},
		{
			any:        []string{"importerror", "cannot import name"},
			suggestion: "Check the exported symbol name and watch out for circular imports.",
		},
		{
			any:        []string{"indentationerror", "taberror"},
			suggestion: "Fix inconsistent indentation and use spaces instead of mixing tabs and spaces.",
		},
		{
			any:        []string{"syntaxerror"},
			suggestion: "Check for missing colons, unmatched parentheses/brackets, or invalid syntax.",
		},
		{
			any:        []string{"typeerror"},
			suggestion: "Check the argument count and value types passed to the function or operator.",
		},
		{
			any:        []string{"attributeerror"},
			suggestion: "Verify the object type and ensure it is not None before accessing attributes.",
		},
		{
			any:        []string{"keyerror"},
			suggestion: "Check that the key exists in the dictionary or use .get() with a fallback.",
		},
		{
			any:        []string{"valueerror"},
			suggestion: "Validate input format and value ranges before parsing or unpacking.",
		},
		{
			any:        []string{"filenotfounderror"},
			suggestion: "Check the file path and current working directory.",
		},
		{
			any:        []string{"unboundlocalerror", "nameerror"},
			suggestion: "Define or initialize the variable before referencing it in this scope.",
		},
		{
			any:        []string{"recursionerror"},
			suggestion: "Check the base case in your recursive function to prevent infinite recursion.",
		},
	},
	Tool("pytest"): {
		{
			any:        []string{"assertionerror", "assert "},
			suggestion: "Compare the left and right values in the failing assert expression.",
		},
		{
			all:        []string{"fixture", "not found"},
			suggestion: "Check the fixture name, scope, and whether it is defined in conftest.py.",
		},
		{
			any:        []string{"error collecting", "collection error"},
			suggestion: "Fix import or syntax errors in the test file before running pytest.",
		},
		{
			any:        []string{"no tests ran", "collected 0 items"},
			suggestion: "Check test file names (test_*.py) and function prefixes (test_*).",
		},
		{
			any:        []string{"modulenotfounderror", "no module named"},
			suggestion: "Run pytest inside the project virtualenv or with python -m pytest.",
		},
		{
			any:        []string{"timeout", "timed out"},
			suggestion: "Check for hanging I/O/mocks or increase the pytest timeout.",
		},
	},
	Tool("eslint"): {
		{
			any:        []string{"parsing error"},
			suggestion: "Fix the syntax error or check parser/parserOptions in your ESLint config.",
		},
		{
			any:        []string{"couldn't find an eslint.config", "no eslint configuration found", "eslint couldn't find a configuration"},
			suggestion: "Add an eslint.config.js (flat config) or verify the working directory.",
		},
		{
			all:        []string{"definition for rule", "was not found"},
			suggestion: "Install or register the missing ESLint plugin that provides this rule.",
		},
		{
			any:        []string{"unused"},
			suggestion: "Remove the unused code or prefix intentionally unused parameters with _.",
		},
	},
	Tool("prettier"): {
		{
			any:        []string{"code style issues found", "forgot to run prettier"},
			suggestion: "Run prettier --write to automatically format the reported files.",
		},
		{
			any:        []string{"syntaxerror", "unexpected token"},
			suggestion: "Fix the syntax error in the file before running Prettier.",
		},
		{
			any:        []string{"no parser could be inferred"},
			suggestion: "Pass --parser explicitly or check the file extension.",
		},
		{
			any:        []string{"cannot find package", "cannot find module"},
			suggestion: "Install the missing Prettier plugin referenced in your config file.",
		},
	},
	Tool("node"): {
		{
			any:        []string{"cannot find module", "err_module_not_found"},
			suggestion: "Check the relative import path, file extension, and node_modules installation.",
		},
		{
			any:        []string{"require() of es module", "err_require_esm"},
			suggestion: "Replace require() with dynamic import() or align ESM/CommonJS module settings.",
		},
		{
			any:        []string{"cannot use import statement outside a module"},
			suggestion: "Set \"type\": \"module\" in package.json or rename the file to .mjs.",
		},
		{
			any:        []string{"eaddrinuse", "address already in use"},
			suggestion: "Stop the process already bound to that port or choose another port.",
		},
		{
			any:        []string{"econnrefused", "connection refused"},
			suggestion: "Verify that the target database or upstream service is running.",
		},
		{
			any:        []string{"heap out of memory", "allocation failed"},
			suggestion: "Check for memory leaks or increase heap size via NODE_OPTIONS=--max-old-space-size.",
		},
		{
			any:        []string{"unhandledpromiserejection", "unhandled promise rejection"},
			suggestion: "Add a try/catch around await or attach a .catch() handler to the Promise.",
		},
	},
	Tool("terraform"): {
		{
			any:        []string{"plugin reinitialization required", "run \"terraform init\"", "inconsistent dependency lock file"},
			suggestion: "Run terraform init (or terraform init -upgrade) to install required providers.",
		},
		{
			any:        []string{"error acquiring the state lock", "state lock"},
			suggestion: "Wait for other runs to finish; only force-unlock after confirming the lock is stale and belongs to your failed operation.",
		},
		{
			any:        []string{"unsupported argument", "an argument named"},
			suggestion: "Check the attribute name against the provider resource schema version.",
		},
		{
			any:        []string{"missing required argument", "is required, but no definition was found"},
			suggestion: "Set the required resource argument or variable value.",
		},
		{
			any:        []string{"reference to undeclared", "has not been declared"},
			suggestion: "Declare the variable, local, resource, or module output before referencing it.",
		},
		{
			any:        []string{"invalid value for variable", "variable validation failed"},
			suggestion: "Check the variable type and validation constraints in variables.tf / *.tfvars.",
		},
		{
			any:        []string{"cycle:"},
			suggestion: "Break the circular resource dependency using intermediate data sources or refactored references.",
		},
		{
			any:        []string{"unauthorized", "accessdenied", "invalidclienttokenid", "credentials"},
			suggestion: "Refresh cloud provider credentials and verify IAM permissions.",
		},
	},
	Wrangler: {
		{
			any:        []string{"authentication", "not logged in", "api token", "code: 10000"},
			suggestion: "Check wrangler login or CLOUDFLARE_API_TOKEN permissions.",
		},
		{
			any:        []string{"wrangler.toml", "wrangler.json"},
			suggestion: "Check the syntax and required fields (name, main, compatibility_date) in your Wrangler config.",
		},
		{
			any:        []string{"binding", "kv namespace", "d1", "r2 bucket", "durable object"},
			suggestion: "Verify that the binding name and resource ID exist in Cloudflare and match your config.",
		},
		{
			any:        []string{"size limit", "exceeded", "script too large"},
			suggestion: "Reduce bundle size by trimming large dependencies or splitting static assets.",
		},
		{
			any:        []string{"account_id", "multiple accounts"},
			suggestion: "Set account_id in wrangler.toml or CLOUDFLARE_ACCOUNT_ID in your environment.",
		},
		{
			any:        []string{"compatibility_date"},
			suggestion: "Add or update compatibility_date in wrangler.toml (e.g. \"2025-01-01\").",
		},
	},
	Tool("gh"): {
		{
			any:        []string{"not logged into any github hosts", "gh auth login", "authentication required"},
			suggestion: "Run gh auth login or set a valid GH_TOKEN / GITHUB_TOKEN environment variable.",
		},
		{
			any:        []string{"http 401", "bad credentials"},
			suggestion: "Refresh your GitHub token with gh auth refresh or generate a new PAT.",
		},
		{
			any:        []string{"http 403", "resource not accessible", "insufficient scopes", "must have admin rights"},
			suggestion: "Check repository permissions or add missing token scopes via gh auth refresh -s <scope>.",
		},
		{
			any:        []string{"http 404", "could not resolve to a repository", "not found"},
			suggestion: "Verify the owner/repo name, branch/PR number, and access permissions.",
		},
		{
			any:        []string{"rate limit exceeded", "api rate limit"},
			suggestion: "Wait for the GitHub API rate limit reset or authenticate with a token for higher limits.",
		},
		{
			any:        []string{"no git remotes found", "not a git repository"},
			suggestion: "Run gh inside a cloned git repository or pass --repo owner/name explicitly.",
		},
		{
			any:        []string{"pull request already exists"},
			suggestion: "Use gh pr view or gh pr checkout to inspect the existing pull request.",
		},
	},
	GCloud: {
		{
			any:        []string{"permission denied", "permission_denied", "does not have"},
			suggestion: "Check the active gcloud account, project, and IAM role.",
		},
		{
			any:        []string{"authentication scopes", "insufficient authentication"},
			suggestion: "Check the credential scopes and active gcloud configuration.",
		},
		{
			any:        []string{"not logged in", "no active account", "reauthentication", "invalid_grant"},
			suggestion: "Run gcloud auth login (or gcloud auth application-default login) to refresh credentials.",
		},
		{
			any:        []string{"api has not been used", "is disabled", "service_disabled"},
			suggestion: "Enable the required Google Cloud API in the target project.",
		},
		{
			any:        []string{"quota exceeded", "resource_exhausted"},
			suggestion: "Check project quotas in Cloud Console or choose another region.",
		},
		{
			all:        []string{"project", "not set"},
			suggestion: "Set a default project with gcloud config set project <PROJECT_ID>.",
		},
	},
	NPM: {
		{any: []string{"missing script"}, suggestion: "Run npm run to list scripts defined in package.json."},
		{any: []string{"eresolve"}, suggestion: "Inspect conflicting dependency and peer dependency versions."},
		{any: []string{"e401", "e403"}, suggestion: "Check registry authentication and package permissions."},
	},
	Docker: {
		{any: []string{"failed to solve"}, suggestion: "Inspect the failing Dockerfile step and preceding build output."},
	},
}

// diagnosticSuggestion offers conservative, actionable hints for known codes.
func diagnosticSuggestion(d *Diagnostic) string {
	if d == nil {
		return ""
	}
	if suggestion := codeSuggestions[d.Code]; suggestion != "" {
		return suggestion
	}
	message := strings.ToLower(d.Message)
	for _, rule := range toolSuggestionRules[d.Tool] {
		if rule.matches(message) {
			return rule.suggestion
		}
	}
	return ""
}
