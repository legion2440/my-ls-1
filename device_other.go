//go:build !linux

package main

import "io/fs"

func devMajor(rdev uint64) int { return 0 }

func devMinor(rdev uint64) int { return 0 }

func deviceNumbers(info fs.FileInfo) (string, bool) {
	return "", false
}
