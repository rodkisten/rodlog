package main

import "testing"

func TestValidFilterWidth(t *testing.T) {
	for _, width := range []int{
		12, 32, 38, 40, 80, 120, 1000,
	} {
		if !validFilterWidth(width) {
			t.Fatalf("rejected width: %d", width)
		}
	}

	for _, width := range []int{
		-1, 0, 1, 11, 1001,
	} {
		if validFilterWidth(width) {
			t.Fatalf("accepted width: %d", width)
		}
	}
}
