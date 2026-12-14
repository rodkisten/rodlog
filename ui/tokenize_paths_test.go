package ui

import "testing"

func TestSemanticPaths(t *testing.T) {
 for _, path := range []string{"src/index.ts:42:8", "./packages/database", "/home/rod/code", "main.go", "apps/web/src/GardenVideo.tsx(128,17)"} {
  spans := TokenizeText("open "+path+" now")
  if Line(Result, Text, spans...).PlainText() != "open "+path+" now" { t.Fatal("text changed") }
  if len(spans)!=3 || spans[1].Role!=File || spans[1].Text!=path { t.Fatalf("%s: %#v",path,spans) }
 }
 spans:=TokenizeText("https://migos.club/src/index.ts")
 if len(spans)!=1 || spans[0].Role!=URL { t.Fatal("URL precedence lost") }
}
