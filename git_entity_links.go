package rodlog

import (
 "net/url"
 "regexp"
 "strings"
)

var gitBranchStatus = regexp.MustCompile(`^On branch ([^\s]+)$`)
var gitBranchTracking = regexp.MustCompile(`^Your branch is up to date with '([^']+)'\.$`)
var gitBranchName = regexp.MustCompile(`^[A-Za-z0-9_./-]+$`)

func gitRepositoryRoot(base string) string {
 for _, suffix:=range []string{"/-/commit/","/commit/","/commits/"} {
  if strings.HasSuffix(base,suffix) {return strings.TrimSuffix(base,suffix)}
 }
 return ""
}

func gitBranchURL(base, branch string) string {
 root:=gitRepositoryRoot(base)
 if root=="" || !gitBranchName.MatchString(branch) || strings.Contains(branch,"..") || strings.HasPrefix(branch,"/") || strings.HasSuffix(branch,"/") {return ""}
 for _, part:=range strings.Split(branch,"/") {if part=="" || part=="." || part==".." {return ""}}
 route:="/tree/"
 if strings.HasPrefix(root,"https://gitlab.com/") {route="/-/tree/"}
 if strings.HasPrefix(root,"https://bitbucket.org/") {route="/src/"}
 return root+route+url.PathEscape(branch)
}

func (s *TerminalStream) gitEntityLink(target,label string) string {
 return "\x1b["+s.Colors.Style(RoleCode)+";4m"+osc8Link(target,label)+"\x1b[0m"
}

func (s *TerminalStream) linkGitBranch(line,base string)(string,bool) {
 clean:=strings.TrimRight(line,"\r\n")
 branch:=""
 label:=""
 if m:=gitBranchStatus.FindStringSubmatch(clean);m!=nil {branch=m[1];label=branch}
 if m:=gitBranchTracking.FindStringSubmatch(clean);m!=nil && strings.HasPrefix(m[1],"origin/") {label=m[1];branch=strings.TrimPrefix(label,"origin/")}
 if branch=="" {return line,false}
 target:=gitBranchURL(base,branch)
 if target=="" {return line,false}
 i:=strings.LastIndex(line,label)
 return line[:i]+s.gitEntityLink(target,label)+line[i+len(label):],true
}
