package rodlog

import (
 "strings"
 "testing"
)

func TestStructuralThemeRoles(t *testing.T) {
 colors,err:=ParseSemanticColors(SemanticColors{Divider:"#123456",Border:"35",Link:"32",Subtle:"94"})
 if err!=nil { t.Fatal(err) }
 for role,want:=range map[SemanticRole]string{RoleDivider:"38;2;18;52;86",RoleBorder:"35",RoleLink:"4;32",RoleSubtle:"94"} {
  if got:=colors.Style(role);got!=want { t.Errorf("%s: %s != %s",role,got,want) }
 }
 if !strings.Contains(renderResponsiveDivider(Options{SemanticColors:colors},""),"38;2;18;52;86") { t.Fatal("divider ignores theme") }
}
