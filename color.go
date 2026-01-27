package main

import (
	"io/fs"
	"os"
	"strings"
)

const (
	defaultDirColor  = "01;34"
	defaultLinkColor = "01;36"
	defaultExecColor = "01;32"
)

func stdoutIsTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func colorEnabled(when ColorWhen) bool {
	return when == ColorAlways || (when == ColorAuto && stdoutIsTTY())
}

func parseLSColors() map[string]string {
	codes := make(map[string]string)
	raw := os.Getenv("LS_COLORS")
	if raw == "" {
		return codes
	}
	parts := strings.Split(raw, ":")
	for _, part := range parts {
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 || kv[0] == "" {
			continue
		}
		codes[kv[0]] = kv[1]
	}
	return codes
}

func colorizeName(name string, kind string, enabled bool, codes map[string]string) string {
	if !enabled || kind == "" {
		return name
	}
	code := codes[kind]
	if code == "" {
		switch kind {
		case "di":
			code = defaultDirColor
		case "ln":
			code = defaultLinkColor
		case "ex":
			code = defaultExecColor
		}
	}
	if code == "" {
		return name
	}
	return "\x1b[" + code + "m" + name + "\x1b[0m"
}

func colorizePathName(name string, kind string, enabled bool, codes map[string]string) string {
	if !enabled || kind == "" {
		return name
	}
	idx := strings.LastIndex(name, "/")
	if alt := strings.LastIndex(name, "\\"); alt > idx {
		idx = alt
	}
	if idx == -1 {
		return colorizeName(name, kind, enabled, codes)
	}
	prefix := name[:idx+1]
	base := name[idx+1:]
	return prefix + colorizeName(base, kind, enabled, codes)
}

func entryKind(entry os.DirEntry, info fs.FileInfo) string {
	if entry != nil && entry.Type()&fs.ModeSymlink != 0 {
		return "ln"
	}
	if entry != nil {
		return infoKind(entry.Name(), info)
	}
	return infoKind("", info)
}

func infoKind(name string, info fs.FileInfo) string {
	if info == nil {
		return ""
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return "ln"
	}
	if info.IsDir() {
		return "di"
	}
	if isExecutable(name, info) {
		return "ex"
	}
	return ""
}
