package rodlog

import "testing"

func TestProgressOriginTheme(t *testing.T) {
 colors := SemanticColors{OriginColors: map[string]string{"@orb/api":"35","DOCKER":"32"}}
 if got := progressOriginColor("@orb/api", colors); got != "35" { t.Fatal(got) }
 if got := progressOriginColor("docker", colors); got != "32" { t.Fatal(got) }
 if got := progressOriginColor("unknown", colors); got != originColor("unknown") { t.Fatal(got) }
}
