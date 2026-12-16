package rodlog

func diffIndentGuide(guide string) string {
 if guide=="" {return ""}
 return "\x1b[38;2;65;73;87m"+guide+"\x1b[0m"
}
