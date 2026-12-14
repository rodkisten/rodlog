package rodlog

import (
 "net/url"
 "regexp"
 "strings"
 "unicode"
)

var commitHash = regexp.MustCompile(`\b[0-9a-fA-F]{7,40}\b`)
var commitRange = regexp.MustCompile(`[0-9a-fA-F]{7,40}\.{2,3}[0-9a-fA-F]{7,40}`)
var commitRecord = regexp.MustCompile(`^(?:commit [0-9a-fA-F]{7,40}\b|\[[^\]\r\n]+ [0-9a-fA-F]{7,40}\])`)

// GitCommitBase accepts known hosting providers, never arbitrary remote URLs.
func GitCommitBase(remote string) string {
 remote = strings.TrimSpace(remote)
 if strings.IndexFunc(remote, unicode.IsControl)>=0 { return "" }
 if strings.HasPrefix(remote,"git@") {
  host,path,ok:=strings.Cut(strings.TrimPrefix(remote,"git@"),":")
  if !ok { return "" }
  remote="https://"+host+"/"+path
 }
 u,err:=url.Parse(remote)
 if err!=nil || (u.Scheme!="https" && u.Scheme!="ssh" && u.Scheme!="http") { return "" }
 host:=strings.ToLower(u.Hostname())
 path:=strings.TrimSuffix(strings.Trim(u.Path,"/"),".git")
 parts:=strings.Split(path,"/")
 if len(parts)<2 { return "" }
 for _, part:=range parts { if part=="" || part=="." || part==".." || !regexp.MustCompile(`^[A-Za-z0-9_.-]+$`).MatchString(part) {return ""} }
 switch host {
 case "github.com": if len(parts)!=2{return ""}; return "https://"+host+"/"+path+"/commit/"
 case "gitlab.com": return "https://"+host+"/"+path+"/-/commit/"
 case "bitbucket.org": if len(parts)!=2{return ""}; return "https://"+host+"/"+path+"/commits/"
 }
 return ""
}

func (s *TerminalStream) linkGitCommits(line string) (string,bool) {
 if s.NoCommitLinks {return line,false}
 if linked,ok:=s.linkGitHubEntities(line);ok {return linked,true}
 clean:=strings.TrimSpace(line)
 if strings.HasPrefix(clean,"From ") || strings.HasPrefix(clean,"To ") {
  remote:=clean[strings.IndexByte(clean,' ')+1:]
  s.commitBase=GitCommitBase(remote)
  s.commitRemoteSeen=true
  if root:=gitRepositoryRoot(s.commitBase);root!="" {
   return strings.Replace(line,remote,s.gitEntityLink(root,remote),1),true
  }
  return line,false
 }
 base:=s.commitBase
 if base=="" && !s.commitRemoteSeen {base=GitCommitBase(s.GitRemote)}
 if linked,ok:=s.linkGitBranch(line,base);ok {return linked,true}
 if !commitRecord.MatchString(clean) && !(gitUpdatePattern.MatchString(clean) || gitRefPattern.MatchString(line) && commitRange.MatchString(line)) {return line,false}
 if base=="" {return line,false}
 // Restrict matching to the recognized range or commit header, not arbitrary messages.
 start,end:=0,0
 if m:=commitRange.FindStringIndex(line);m!=nil && !commitRecord.MatchString(clean) {start,end=m[0],m[1]} else if m:=commitRecord.FindStringIndex(line);m!=nil {start,end=m[0],m[1]} else {return line,false}
 segment:=line[start:end]
 linked:=commitHash.ReplaceAllStringFunc(segment,func(hash string)string{
  return "\x1b["+s.Colors.Style(RoleCode)+";4m"+osc8Link(base+hash,hash)+"\x1b[0m"
 })
 return line[:start]+linked+line[end:],linked!=segment
}
