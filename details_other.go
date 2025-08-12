//go:build !linux && !darwin && !freebsd && !windows

package main

import "io/fs"

// getPlatformDetails provides a fallback for unsupported platforms.
func getPlatformDetails(info fs.FileInfo) platformDetails {
	// This will be used for any OS that is not Unix or Windows,
	// ensuring that the build does not fail.
	return platformDetails{
		nlink:  1,
		owner:  "N/A",
		group:  "N/A",
		blocks: 0,
	}
}
