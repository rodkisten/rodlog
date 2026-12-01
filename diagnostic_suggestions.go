package rodlog

import "strings"

type suggestionRule struct {
	patterns   []string
	suggestion string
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
	"TS2774": "Await the Promise before using it in a boolean condition.",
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
	"no-unused-vars":                     "Remove the unused variable or prefix it with _ if intentional.",
	"@typescript-eslint/no-unused-vars":  "Remove the unused variable or prefix it with _ if intentional.",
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
			patterns:   []string{"modulenotfounderror", "no module named"},
			suggestion: "Activate the right virtual environment or install the missing package.",
		},
		{
			patterns:   []string{"importerror", "cannot import name"},
			suggestion: "Check the exported symbol name and watch out for circular imports.",
		},
		{
			patterns:   []string{"indentationerror", "taberror"},
			suggestion: "Fix inconsistent indentation and use spaces instead of mixing tabs and spaces.",
		},
		{
			patterns:   []string{"syntaxerror"},
			suggestion: "Check for missing colons, unmatched parentheses/brackets, or invalid syntax.",
		},
		{
			patterns:   []string{"typeerror"},
			suggestion: "Check the argument count and value types passed to the function or operator.",
		},
		{
			patterns:   []string{"attributeerror"},
			suggestion: "Verify the object type and ensure it is not None before accessing attributes.",
		},
		{
			patterns:   []string{"keyerror"},
			suggestion: "Check that the key exists in the dictionary or use .get() with a fallback.",
		},
		{
			patterns:   []string{"valueerror"},
			suggestion: "Validate input format and value ranges before parsing or unpacking.",
		},
		{
			patterns:   []string{"filenotfounderror"},
			suggestion: "Check the file path and current working directory.",
		},
		{
			patterns:   []string{"unboundlocalerror", "nameerror"},
			suggestion: "Define or initialize the variable before referencing it in this scope.",
		},
		{
			patterns:   []string{"recursionerror"},
			suggestion: "Check the base case in your recursive function to prevent infinite recursion.",
		},
	},
	Tool("pytest"): {
		{
			patterns:   []string{"assertionerror", "assert "},
			suggestion: "Compare the left and right values in the failing assert expression.",
		},
		{
			patterns:   []string{"fixture", "not found"},
			suggestion: "Check the fixture name, scope, and whether it is defined in conftest.py.",
		},
		{
			patterns:   []string{"error collecting", "collection error"},
			suggestion: "Fix import or syntax errors in the test file before running pytest.",
		},
		{
			patterns:   []string{"no tests ran", "collected 0 items"},
			suggestion: "Check test file names (test_*.py) and function prefixes (test_*).",
		},
		{
			patterns:   []string{"modulenotfounderror", "no module named"},
			suggestion: "Run pytest inside the project virtualenv or with python -m pytest.",
		},
		{
			patterns:   []string{"timeout", "timed out"},
			suggestion: "Check for hanging I/O/mocks or increase the pytest timeout.",
		},
	},
	Tool("eslint"): {
		{
			patterns:   []string{"parsing error"},
			suggestion: "Fix the syntax error or check parser/parserOptions in your ESLint config.",
		},
		{
			patterns:   []string{"couldn't find an eslint.config", "no eslint configuration found", "eslint couldn't find a configuration"},
			suggestion: "Add an eslint.config.js (flat config) or verify the working directory.",
		},
		{
			patterns:   []string{"definition for rule", "was not found"},
			suggestion: "Install or register the missing ESLint plugin that provides this rule.",
		},
		{
			patterns:   []string{"unused"},
			suggestion: "Remove the unused code or prefix intentionally unused parameters with _.",
		},
	},
	Tool("prettier"): {
		{
			patterns:   []string{"code style issues found", "forgot to run prettier"},
			suggestion: "Run prettier --write to automatically format the reported files.",
		},
		{
			patterns:   []string{"syntaxerror", "unexpected token"},
			suggestion: "Fix the syntax error in the file before running Prettier.",
		},
		{
			patterns:   []string{"no parser could be inferred"},
			suggestion: "Pass --parser explicitly or check the file extension.",
		},
		{
			patterns:   []string{"cannot find package", "cannot find module", "plugin"},
			suggestion: "Install the missing Prettier plugin referenced in your config file.",
		},
	},
	Tool("node"): {
		{
			patterns:   []string{"cannot find module", "err_module_not_found"},
			suggestion: "Check the relative import path, file extension, and node_modules installation.",
		},
		{
			patterns:   []string{"require() of es module", "err_require_esm"},
			suggestion: "Replace require() with dynamic import() or align ESM/CommonJS module settings.",
		},
		{
			patterns:   []string{"cannot use import statement outside a module"},
			suggestion: "Set \"type\": \"module\" in package.json or rename the file to .mjs.",
		},
		{
			patterns:   []string{"eaddrinuse", "address already in use"},
			suggestion: "Stop the process already bound to that port or choose another port.",
		},
		{
			patterns:   []string{"econnrefused", "connection refused"},
			suggestion: "Verify that the target database or upstream service is running.",
		},
		{
			patterns:   []string{"heap out of memory", "allocation failed"},
			suggestion: "Check for memory leaks or increase heap size via NODE_OPTIONS=--max-old-space-size.",
		},
		{
			patterns:   []string{"unhandledpromiserejection", "unhandled promise rejection"},
			suggestion: "Add a try/catch around await or attach a .catch() handler to the Promise.",
		},
	},
	Tool("terraform"): {
		{
			patterns:   []string{"plugin reinitialization required", "run \"terraform init\"", "inconsistent dependency lock file"},
			suggestion: "Run terraform init (or terraform init -upgrade) to install required providers.",
		},
		{
			patterns:   []string{"error acquiring the state lock", "state lock"},
			suggestion: "Wait for other runs to finish or unlock stale locks with terraform force-unlock <ID>.",
		},
		{
			patterns:   []string{"unsupported argument", "an argument named"},
			suggestion: "Check the attribute name against the provider resource schema version.",
		},
		{
			patterns:   []string{"missing required argument", "is required, but no definition was found"},
			suggestion: "Set the required resource argument or variable value.",
		},
		{
			patterns:   []string{"reference to undeclared", "has not been declared"},
			suggestion: "Declare the variable, local, resource, or module output before referencing it.",
		},
		{
			patterns:   []string{"invalid value for variable", "variable validation failed"},
			suggestion: "Check the variable type and validation constraints in variables.tf / *.tfvars.",
		},
		{
			patterns:   []string{"cycle:"},
			suggestion: "Break the circular resource dependency using intermediate data sources or refactored references.",
		},
		{
			patterns:   []string{"unauthorized", "accessdenied", "invalidclienttokenid", "credentials"},
			suggestion: "Refresh cloud provider credentials and verify IAM permissions.",
		},
	},
	Wrangler: {
		{
			patterns:   []string{"authentication", "not logged in", "api token", "code: 10000"},
			suggestion: "Check wrangler login or CLOUDFLARE_API_TOKEN permissions.",
		},
		{
			patterns:   []string{"wrangler.toml", "wrangler.json"},
			suggestion: "Check the syntax and required fields (name, main, compatibility_date) in your Wrangler config.",
		},
		{
			patterns:   []string{"binding", "kv namespace", "d1", "r2 bucket", "durable object"},
			suggestion: "Verify that the binding name and resource ID exist in Cloudflare and match your config.",
		},
		{
			patterns:   []string{"size limit", "exceeded", "script too large"},
			suggestion: "Reduce bundle size by trimming large dependencies or splitting static assets.",
		},
		{
			patterns:   []string{"account_id", "multiple accounts"},
			suggestion: "Set account_id in wrangler.toml or CLOUDFLARE_ACCOUNT_ID in your environment.",
		},
		{
			patterns:   []string{"compatibility_date"},
			suggestion: "Add or update compatibility_date in wrangler.toml (e.g. \"2025-01-01\").",
		},
	},
	Tool("gh"): {
		{
			patterns:   []string{"not logged into any github hosts", "gh auth login", "authentication required"},
			suggestion: "Run gh auth login or set a valid GH_TOKEN / GITHUB_TOKEN environment variable.",
		},
		{
			patterns:   []string{"http 401", "bad credentials"},
			suggestion: "Refresh your GitHub token with gh auth refresh or generate a new PAT.",
		},
		{
			patterns:   []string{"http 403", "resource not accessible", "insufficient scopes", "must have admin rights"},
			suggestion: "Check repository permissions or add missing token scopes via gh auth refresh -s <scope>.",
		},
		{
			patterns:   []string{"http 404", "could not resolve to a repository", "not found"},
			suggestion: "Verify the owner/repo name, branch/PR number, and access permissions.",
		},
		{
			patterns:   []string{"rate limit exceeded", "api rate limit"},
			suggestion: "Wait for the GitHub API rate limit reset or authenticate with a token for higher limits.",
		},
		{
			patterns:   []string{"no git remotes found", "not a git repository"},
			suggestion: "Run gh inside a cloned git repository or pass --repo owner/name explicitly.",
		},
		{
			patterns:   []string{"pull request already exists"},
			suggestion: "Use gh pr view or gh pr checkout to inspect the existing pull request.",
		},
	},
	GCloud: {
		{
			patterns:   []string{"permission denied", "permission_denied", "does not have"},
			suggestion: "Check the active gcloud account, project, and IAM role.",
		},
		{
			patterns:   []string{"authentication scopes", "insufficient authentication"},
			suggestion: "Check the credential scopes and active gcloud configuration.",
		},
		{
			patterns:   []string{"not logged in", "no active account", "reauthentication", "invalid_grant"},
			suggestion: "Run gcloud auth login (or gcloud auth application-default login) to refresh credentials.",
		},
		{
			patterns:   []string{"api has not been used", "is disabled", "service_disabled"},
			suggestion: "Enable the required Google Cloud API in the target project.",
		},
		{
			patterns:   []string{"quota exceeded", "resource_exhausted"},
			suggestion: "Check project quotas in Cloud Console or choose another region.",
		},
		{
			patterns:   []string{"project", "not set"},
			suggestion: "Set a default project with gcloud config set project <PROJECT_ID>.",
		},
	},
	NPM: {
		{
			patterns:   []string{"missing script"},
			suggestion: "Run npm run to list scripts defined in package.json.",
		},
		{
			patterns:   []string{"eresolve", "unable to resolve dependency tree"},
			suggestion: "Align conflicting peer dependencies or test with --legacy-peer-deps.",
		},
		{
			patterns:   []string{"e404", "404 not found"},
			suggestion: "Check the package name, version tag, and registry configuration.",
		},
		{
			patterns:   []string{"e401", "e403", "eneedauth"},
			suggestion: "Run npm login or verify your registry auth token in .npmrc.",
		},
		{
			patterns:   []string{"etimedout", "econnreset", "enotfound", "network"},
			suggestion: "Check network connectivity, proxy settings, and registry reachability.",
		},
		{
			patterns:   []string{"eacces", "eperm"},
			suggestion: "Avoid sudo with npm; fix directory ownership or use a Node version manager.",
		},
		{
			patterns:   []string{"enoent", "package.json"},
			suggestion: "Ensure you are running npm inside a directory containing package.json.",
		},
	},
	PNPM: {
		{
			patterns:   []string{"outdated lockfile", "cannot install with \"frozen-lockfile\""},
			suggestion: "Run pnpm install locally and commit the updated pnpm-lock.yaml.",
		},
		{
			patterns:   []string{"peer dependencies"},
			suggestion: "Align the peer dependency versions listed in the warning.",
		},
		{
			patterns:   []string{"command not found", "missing script"},
			suggestion: "Check scripts in package.json or verify the binary is installed in node_modules.",
		},
	},
	Docker: {
		{
			patterns:   []string{"failed to solve"},
			suggestion: "Inspect the failing Dockerfile step and preceding build output.",
		},
		{
			patterns:   []string{"failed to compute cache key", "not found"},
			suggestion: "Check that COPY/ADD source paths exist inside the build context and are not in .dockerignore.",
		},
		{
			patterns:   []string{"pull access denied", "manifest unknown", "repository does not exist"},
			suggestion: "Verify the base image name/tag and run docker login if the registry is private.",
		},
		{
			patterns:   []string{"cannot connect to the docker daemon", "is the docker daemon running"},
			suggestion: "Start the Docker daemon or Docker Desktop and check socket permissions.",
		},
		{
			patterns:   []string{"no space left on device"},
			suggestion: "Reclaim disk space by removing unused images and build cache (docker system prune).",
		},
		{
			patterns:   []string{"dockerfile parse error", "unknown instruction"},
			suggestion: "Check Dockerfile instruction spelling and line continuations (\\).",
		},
	},
	GoCompiler: {
		{
			patterns:   []string{"imported and not used"},
			suggestion: "Remove the unused import or use a blank identifier (_) only for side effects.",
		},
		{
			patterns:   []string{"declared and not used"},
			suggestion: "Use the local variable or replace it with _ if intentionally ignored.",
		},
		{
			patterns:   []string{"undefined:"},
			suggestion: "Check the identifier spelling, package import, or build tags.",
		},
		{
			patterns:   []string{"cannot use", "in assignment", "as type"},
			suggestion: "Convert the value explicitly or match the expected variable/parameter type.",
		},
		{
			patterns:   []string{"missing return"},
			suggestion: "Ensure every code path in the function ends with a return statement.",
		},
		{
			patterns:   []string{"import cycle not allowed"},
			suggestion: "Extract shared types or helpers into a separate package to break the cycle.",
		},
		{
			patterns:   []string{"cannot take address of", "invalid operation"},
			suggestion: "Assign the expression to a temporary variable before taking its pointer (&).",
		},
	},
	Vitest: {
		{
			patterns:   []string{"expected", "to equal", "to be"},
			suggestion: "Compare the expected and received values in the failing assertion.",
		},
		{
			patterns:   []string{"timed out", "timeout"},
			suggestion: "Await pending promises or increase the test timeout if the operation is slow.",
		},
		{
			patterns:   []string{"cannot find module", "failed to resolve import"},
			suggestion: "Check the import path, mocks, and resolve.alias settings in vitest.config.",
		},
		{
			patterns:   []string{"snapshot"},
			suggestion: "Review the diff and update snapshots with -u only if the output change is intentional.",
		},
	},
	NodeTest: {
		{
			patterns:   []string{"expected", "to equal", "to be"},
			suggestion: "Compare the expected and actual values in the failing assertion.",
		},
		{
			patterns:   []string{"timed out", "timeout"},
			suggestion: "Ensure async operations complete or adjust the test timeout option.",
		},
	},
}

// diagnosticSuggestion offers conservative, actionable hints for known codes.
func diagnosticSuggestion(d *Diagnostic) string {
	if d == nil {
		return ""
	}
	if hint, ok := codeSuggestions[d.Code]; ok {
		return hint
	}

	message := strings.ToLower(d.Message)
	for _, rule := range toolSuggestionRules[d.Tool] {
		for _, pattern := range rule.patterns {
			if strings.Contains(message, pattern) {
				return rule.suggestion
			}
		}
	}

	return ""
}
