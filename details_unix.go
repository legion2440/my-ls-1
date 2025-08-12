//go:build linux || darwin || freebsd

package main

import (
	"io/fs"
	"os/user"
	"strconv"
	"syscall"
)

// getPlatformDetails retrieves platform-specific details for a file on Unix-like systems.
func getPlatformDetails(info fs.FileInfo) platformDetails {
	details := platformDetails{
		nlink:  1,
		owner:  "n/a",
		group:  "n/a",
		blocks: 0,
	}

	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		details.nlink = uint64(stat.Nlink)
		details.blocks = stat.Blocks

		uid := strconv.Itoa(int(stat.Uid))
		gid := strconv.Itoa(int(stat.Gid))

		owner, err := user.LookupId(uid)
		if err == nil {
			details.owner = owner.Username
		} else {
			details.owner = uid
		}

		group, err := user.LookupGroupId(gid)
		if err == nil {
			details.group = group.Name
		} else {
			details.group = gid
		}
	}
	return details
}
