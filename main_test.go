package main

import (
	"regexp"
	"testing"
)

func TestVersion(t *testing.T) {
	// The workflows use it in tags and file names
	if !regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`).MatchString(version()) {
		t.Errorf("VERSION must look like 1.0.0, not %q", version())
	}
}
