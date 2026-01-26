//go:build linux

package main

import (
	"fmt"
	"io/fs"
	"syscall"
)

func devMajor(rdev uint64) int {
	return int((rdev>>8)&0xfff | (rdev>>32)&0xfffff000)
}

func devMinor(rdev uint64) int {
	return int((rdev & 0xff) | ((rdev >> 12) & 0xffffff00))
}

func deviceNumbers(info fs.FileInfo) (string, bool) {
	if info.Mode()&fs.ModeDevice == 0 {
		return "", false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("%d, %d", devMajor(uint64(stat.Rdev)), devMinor(uint64(stat.Rdev))), true
}
