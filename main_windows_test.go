//go:build windows

package main

import "testing"

func TestWindowsSkip(t *testing.T) {
	t.Skip("Linux-only")
}
