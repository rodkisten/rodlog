package rodlog

import (
	"regexp"
	"strconv"
	"strings"
)

// GitProgress describes an observed Git transfer snapshot.
type GitProgress struct {
	Phase   string
	Remote  bool
	Percent int
	Current int64
	Total   int64
	Detail  string
	Done    bool
}

var gitProgressPattern = regexp.MustCompile(`^(remote: )?(Counting objects|Compressing objects|Receiving objects|Writing objects|Resolving deltas|Updating files|Checking out files):[[:space:]]+([0-9]{1,3})%[[:space:]]+\(([0-9]+)/([0-9]+)\)(.*)$`)

// ParseGitProgress recognizes English Git progress records, including CR snapshots.
// Unknown or malformed records remain available to the original output renderer.
func ParseGitProgress(record string) (GitProgress, bool) {
	m := gitProgressPattern.FindStringSubmatch(strings.TrimSpace(record))
	if m == nil {
		return GitProgress{}, false
	}
	percent, e1 := strconv.Atoi(m[3])
	current, e2 := strconv.ParseInt(m[4], 10, 64)
	total, e3 := strconv.ParseInt(m[5], 10, 64)
	if e1 != nil || e2 != nil || e3 != nil || percent > 100 || current > total {
		return GitProgress{}, false
	}
	detail := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(m[6]), ","))
	return GitProgress{
		Phase: m[2], Remote: m[1] != "", Percent: percent,
		Current: current, Total: total, Detail: detail,
		Done: detail == "done." || strings.HasSuffix(detail, ", done."),
	}, true
}
