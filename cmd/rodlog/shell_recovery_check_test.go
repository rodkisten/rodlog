package main

import "testing"

func TestShouldRecover(t *testing.T) {
 names:=[]string{"checkout","status","switch","checkout--worker","co"}
 for _,tc:=range []struct{word string;want bool}{
  {"chekotu",true},{"checkout",false},{"co",false},{"checkout--worker",false},{"unrelated",false},
 } {
  if got:=shouldRecover(tc.word,names);got!=tc.want {t.Errorf("%s: got %v want %v",tc.word,got,tc.want)}
 }
}
