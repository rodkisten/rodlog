package rodlog

import "testing"

func TestPythonExceptionRecognition(t *testing.T){
 for _,line:=range []string{"ValueError: invalid input","builtins.TypeError: bad value","KeyboardInterrupt","SystemExit: 1"}{
  if !pythonException.MatchString(line){t.Fatal(line)}
 }
 if pythonException.MatchString("INFO Starting"){t.Fatal("ordinary log matched")}
}
