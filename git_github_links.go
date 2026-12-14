package rodlog

import (
 "regexp"
 "strings"
)

var githubEntityURL = regexp.MustCompile(`https://github\.com/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/(?:pull/[0-9]+|issues/[0-9]+|actions/runs/[0-9]+|releases/tag/[A-Za-z0-9_.-]+)(?:/attempts/[0-9]+)?\b`)
var githubQualifiedEntity = regexp.MustCompile(`\b([A-Za-z0-9-]+/[A-Za-z0-9_.-]+)#([0-9]+)\b`)

// Explicit GitHub URLs and qualified issue references carry their own repository.
func (s *TerminalStream) linkGitHubEntities(line string) (string,bool) {
 if s.NoCommitLinks {return line,false}
 if matches:=githubEntityURL.FindAllStringIndex(line,-1);len(matches)>0 {
  var out strings.Builder
  pos:=0
  for _,m:=range matches {
   // Avoid linking a partial URL with a query, fragment or unsupported suffix.
   if m[1]<len(line) && strings.ContainsRune("/?#%=&",rune(line[m[1]])) {continue}
   out.WriteString(line[pos:m[0]])
   value:=line[m[0]:m[1]]
   out.WriteString(s.gitEntityLink(value,value))
   pos=m[1]
  }
  if pos==0{return line,false}
  out.WriteString(line[pos:])
  return out.String(),true
 }
 if !strings.HasPrefix(strings.TrimSpace(line),"gh: ") {return line,false}
 linked:=githubQualifiedEntity.ReplaceAllStringFunc(line,func(value string)string{
  m:=githubQualifiedEntity.FindStringSubmatch(value)
  root:=gitRepositoryRoot(GitCommitBase("https://github.com/"+m[1]))
  if root=="" {return value}
  return s.gitEntityLink(root+"/issues/"+m[2],value)
 })
 return linked,linked!=line
}
