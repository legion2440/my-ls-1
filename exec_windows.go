//go:build windows

package main

import (
	"io/fs"
	"path/filepath"
	"strings"
)

func isExecutable(name string, info fs.FileInfo) bool {
	_ = info
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".exe", ".bat", ".cmd", ".com":
		return true
	default:
		return false
	}
}
