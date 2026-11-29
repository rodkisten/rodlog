package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHelpCacheRoundTrip(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	var out, stderr bytes.Buffer
	help := "Commands:\n  build    Build a project\n"
	if code := runHelpCache("cargo", strings.NewReader(help), &out, &stderr); code != 0 {
		t.Fatalf("cache failed: %s", stderr.String())
	}
	got := cachedHelpChoices("cargo")
	if len(got) != 1 || got[0].Name != "build" {
		t.Fatalf("unexpected cache: %#v", got)
	}
	if code := runHelpCache("cargo", strings.NewReader("invalid"), &out, &stderr); code == 0 {
		t.Fatal("empty help must not replace cache")
	}
	if len(cachedHelpChoices("cargo")) != 1 {
		t.Fatal("cache lost")
	}
}
