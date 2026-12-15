package main

import (
	"fmt"
	"testing"
)

func TestVersionMessage(t *testing.T) {
	version := "1.0.0"
	expected := fmt.Sprintf("version %s of the application", version)
	actual := VersionMessage()
	if expected != actual {
		t.Errorf("\nexpected: %q,\ngot: %q", expected, actual)
	}
}
