package main

import (
 "slices"
 "testing"
)

func TestRecoverySelectorArgs(t *testing.T) {
 if slices.Contains(recoverySelectorArgs(1),"--filter") {t.Fatal("single candidate has filter")}
 if !slices.Contains(recoverySelectorArgs(2),"--filter") {t.Fatal("multiple candidates lack filter")}
}
