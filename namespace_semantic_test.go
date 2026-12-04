package rodlog

import "testing"

func TestGenericNamespace(t *testing.T) {
 for _, namespace:=range []string{"orb-runner","worker","api.v2","build:frontend","custom/service"} {
  event:=ParseBuildEvent("["+namespace+"] {\"stage\":\"ready\",\"level\":\"warning\"}")
  if event==nil || event.Namespace!=namespace || event.Kind!="log.structured" || event.Label!="ready" || event.Level!=Warning {t.Fatalf("%s: %#v",namespace,event)}
  event=ParseBuildEvent("["+namespace+"] PASS compilation (17ms)")
  if event==nil || event.Namespace!=namespace || event.Level!=Success || event.DurationMs!=17 {t.Fatalf("%#v",event)}
 }
}
