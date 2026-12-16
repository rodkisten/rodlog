package ui

import "testing"

func TestCommonTabIndent(t *testing.T) {
 records:=[]string{" \t\tif ok {","-\t\t\told()","+\t\t\tnew()"," \t\t}"}
 levels:=CommonTabIndent(records)
 if levels!=2 {t.Fatal(levels)}
 if got:=DedentPatchRecord(records[2],levels);got!="+\tnew()" {t.Fatal(got)}
 if CommonTabIndent(append(records,"+  spaces"))!=0 {t.Fatal("mixed margin")}
}
