//go:build !linux

package main

import "io/fs"

func deviceMajorMinor(_ fs.FileInfo) (int, int, bool) {
	return 0, 0, false
}
