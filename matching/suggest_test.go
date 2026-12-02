package matching

import "testing"

func TestSuggest(t *testing.T) {
	for _, tc := range []struct {
		query string
		names []string
		want string
	}{
		{"pnmp", []string{"pnpm", "npm", "git"}, "pnpm"},
		{"cat", []string{"bat", "rat"}, ""},
		{"statsu", []string{"status", "stash"}, "status"},
		{"chekout", []string{"checkout", "commit"}, "checkout"},
		{"chekotu", []string{"checkout", "commit"}, "checkout"},
		{"--verbsoe", []string{"--verbose", "--version"}, "--verbose"},
		{"status", []string{"status", "stash"}, ""},
		{"xyz", []string{"checkout", "commit"}, ""},
		{"pnmp", []string{"pnpm", "pnpm"}, "pnpm"},
	} {
		if got := Suggest(tc.query, tc.names); got != tc.want {
			t.Errorf("Suggest(%q, %v) = %q; want %q", tc.query, tc.names, got, tc.want)
		}
	}
}

func TestShortKeyboardSlip(t *testing.T) {
 for _,tc:=range []struct{a,b string;want bool}{
 {"pnmo","pnpm",true},{"abcd","abxy",false},{"xyz","zyx",false},{"pnmp","pnpm",false},
 } {if got:=shortKeyboardSlip([]rune(tc.a),[]rune(tc.b));got!=tc.want {t.Errorf("%s -> %s: %v",tc.a,tc.b,got)}}
 if got:=Suggest("pnmo",[]string{"pnpm","git"});got!="pnpm" {t.Errorf("got %q",got)}
}
