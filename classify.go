package main

import "io/fs"

func classifySuffix(name string, info fs.FileInfo) string {
	if info == nil {
		return ""
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return "@"
	}
	if info.IsDir() {
		return "/"
	}
	if isExecutable(name, info) {
		return "*"
	}
	return ""
}
