package rodlog

import (
 "reflect"
 "testing"
)

func TestProgressItemLabels(t *testing.T) {
 p := progressGroup{items: []string{"vite","typescript"}, itemCounts: map[string]int{"vite":3,"typescript":1}}
 if got := progressItemLabels(p); !reflect.DeepEqual(got, []string{"vite ×3","typescript"}) {
  t.Fatalf("unexpected labels: %v",got)
 }
}
