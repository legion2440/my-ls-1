//go:build !windows

package main

import "io/fs"

func isExecutable(name string, info fs.FileInfo) bool {
	m := info.Mode()
	return m.IsRegular() && (m&0111 != 0)
}
