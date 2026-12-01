package main

import "testing"

func TestMergeGitInventory(t *testing.T) {
	got := mergeGitInventory("checkout\nworktree\nmy-alias\ncheckout\n--bad\n", []CommandChoice{
		{Name:"checkout", Description:"Switch branches"},
		{Name:"creator"},
	})
	if len(got)!=3 || got[0].Description!="Switch branches" || got[2].Name!="my-alias" {
		t.Fatalf("unexpected inventory: %+v",got)
	}
}

func TestEmptyGitInventoryFallback(t *testing.T) {
	got := mergeGitInventory("", []CommandChoice{{Name:"checkout"},{Name:"creator"}})
	if len(got)!=1 || got[0].Name!="checkout" { t.Fatalf("unexpected fallback: %+v",got) }
}
