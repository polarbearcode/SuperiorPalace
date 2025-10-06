package main

import (
	"testing"
)

func TestMainSmokeTest(t *testing.T) {
	// This is a simple smoke test to ensure the main function runs without error.
	if err := run(); err != nil {
		t.Fatalf("main function failed: %v", err)
	}
}