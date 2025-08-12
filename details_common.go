package main

// platformDetails holds platform-specific file information that is not
// available in the standard fs.FileInfo.
type platformDetails struct {
	nlink     uint64
	owner     string
	group     string
	blocks    int64
}
