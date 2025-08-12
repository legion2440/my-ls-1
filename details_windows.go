//go:build windows

package main

import (
	"io/fs"
)

// getPlatformDetails provides a placeholder implementation for Windows.
// Windows does not have the same concepts of nlink, owner/group UIDs, or blocks
// in the same way Unix-like systems do. This provides sensible defaults.
func getPlatformDetails(info fs.FileInfo) platformDetails {
	// The fs.FileInfo.Sys() on Windows returns *syscall.Win32FileAttributeData,
	// which does not contain the same fields as the Unix Stat_t.
	// For simplicity, we return default values. A more complex implementation
	// could use other Windows-specific APIs to get owner SIDs, etc.
	return platformDetails{
		nlink:  1,
		owner:  "N/A",
		group:  "N/A",
		blocks: 0,
	}
}
