package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Flags хранит состояние флагов командной строки, переданных программе.
type Flags struct {
	l bool // -l: длинный формат вывода
	R bool // -R: рекурсивный обход
	a bool // -a: включать скрытые файлы
	r bool // -r: обратный порядок сортировки
	t bool // -t: сортировка по времени изменения

	colorWhen ColorWhen
	classify  bool
}

type ColorWhen int

const (
	ColorNone ColorWhen = iota
	ColorAuto
	ColorAlways
)

// parseArgs обрабатывает аргументы командной строки и возвращает разобранные флаги
// и срез путей.
func parseArgs(args []string) (*Flags, []string) {
	flags := &Flags{}
	paths := []string{}
	afterDashDash := false

	for _, arg := range args {
		if !afterDashDash && arg == "--" {
			afterDashDash = true
			continue
		}
		if !afterDashDash && arg == "--classify" {
			flags.classify = true
			continue
		}
		if !afterDashDash && strings.HasPrefix(arg, "--color") {
			if arg == "--color" {
				flags.colorWhen = ColorAlways
				continue
			}
			if strings.HasPrefix(arg, "--color=") {
				value := strings.TrimPrefix(arg, "--color=")
				switch value {
				case "none":
					flags.colorWhen = ColorNone
				case "auto":
					flags.colorWhen = ColorAuto
				case "always":
					flags.colorWhen = ColorAlways
				default:
					fmt.Fprintf(os.Stderr, "my-ls: invalid --color value '%s'\n", value)
					os.Exit(1)
				}
				continue
			}
		}
		if !afterDashDash && len(arg) > 1 && arg[0] == '-' {
			for _, char := range arg[1:] {
				switch char {
				case 'l':
					flags.l = true
				case 'R':
					flags.R = true
				case 'a':
					flags.a = true
				case 'r':
					flags.r = true
				case 't':
					flags.t = true
				case 'F':
					flags.classify = true
				default:
					fmt.Printf("my-ls: invalid option -- '%c'\n", char)
					os.Exit(1)
				}
			}
		} else {
			paths = append(paths, arg)
		}
	}

	if len(paths) == 0 {
		paths = append(paths, ".")
	}

	return flags, paths
}

// formatPermissions преобразует режим доступа файла в стандартную строку прав `ls -l`.
func formatPermissions(m fs.FileMode) string {
	perms := make([]byte, 10)
	switch {
	case m.IsDir():
		perms[0] = 'd'
	case m&fs.ModeSymlink != 0:
		perms[0] = 'l'
	case m&fs.ModeDevice != 0 && m&fs.ModeCharDevice != 0:
		perms[0] = 'c'
	case m&fs.ModeDevice != 0:
		perms[0] = 'b'
	default:
		perms[0] = '-'
	}

	if m&0400 != 0 {
		perms[1] = 'r'
	} else {
		perms[1] = '-'
	}
	if m&0200 != 0 {
		perms[2] = 'w'
	} else {
		perms[2] = '-'
	}
	if m&0100 != 0 {
		perms[3] = 'x'
	} else {
		perms[3] = '-'
	}
	if m&0040 != 0 {
		perms[4] = 'r'
	} else {
		perms[4] = '-'
	}
	if m&0020 != 0 {
		perms[5] = 'w'
	} else {
		perms[5] = '-'
	}
	if m&0010 != 0 {
		perms[6] = 'x'
	} else {
		perms[6] = '-'
	}
	if m&0004 != 0 {
		perms[7] = 'r'
	} else {
		perms[7] = '-'
	}
	if m&0002 != 0 {
		perms[8] = 'w'
	} else {
		perms[8] = '-'
	}
	if m&0001 != 0 {
		perms[9] = 'x'
	} else {
		perms[9] = '-'
	}

	if m&fs.ModeSetuid != 0 {
		if perms[3] == 'x' {
			perms[3] = 's'
		} else {
			perms[3] = 'S'
		}
	}
	if m&fs.ModeSetgid != 0 {
		if perms[6] == 'x' {
			perms[6] = 's'
		} else {
			perms[6] = 'S'
		}
	}
	if m&fs.ModeSticky != 0 {
		if perms[9] == 'x' {
			perms[9] = 't'
		} else {
			perms[9] = 'T'
		}
	}

	return string(perms)
}

// formatTime форматирует время изменения для вывода в стиле `ls -l`.
// Показывает ЧЧ:ММ для недавних файлов и год для старых.
func formatTime(t time.Time) string {
	if time.Since(t) < 6*30*24*time.Hour { // approx 6 months
		return t.Format("Jan _2 15:04")
	}
	return t.Format("Jan _2  2006")
}

// printLongListing отвечает за логику вывода для флага -l. Она вычисляет
// ширину колонок для выравнивания и выводит подробный, отформатированный список.
func printLongListing(entries []fs.FileInfo, names []string, rawNames []string, kinds []string, basePath string, colorOn bool, colorCodes map[string]string) {
	maxLinks := 0
	sizeWidth := 0
	majWidth := 0
	minWidth := 0
	maxOwner := 0
	maxGroup := 0
	hasDevice := false

	detailsList := make([]platformDetails, len(entries))
	for i, info := range entries {
		details := getPlatformDetails(info)
		detailsList[i] = details

		linksStr := strconv.FormatUint(details.nlink, 10)
		if len(linksStr) > maxLinks {
			maxLinks = len(linksStr)
		}

		if major, minor, ok := deviceMajorMinor(info); ok {
			hasDevice = true
			majorStr := strconv.Itoa(major)
			if len(majorStr) > majWidth {
				majWidth = len(majorStr)
			}
			minorStr := strconv.Itoa(minor)
			if len(minorStr) > minWidth {
				minWidth = len(minorStr)
			}
		} else {
			sizeStr := strconv.FormatInt(info.Size(), 10)
			if len(sizeStr) > sizeWidth {
				sizeWidth = len(sizeStr)
			}
		}

		if len(details.owner) > maxOwner {
			maxOwner = len(details.owner)
		}

		if len(details.group) > maxGroup {
			maxGroup = len(details.group)
		}
	}

	sizeColWidth := sizeWidth
	if hasDevice {
		sizeColWidth = majWidth + 2 + minWidth
	}

	for i, info := range entries {
		details := detailsList[i]

		fmt.Printf("%s ", formatPermissions(info.Mode()))
		fmt.Printf("%*d ", maxLinks, details.nlink)

		fmt.Printf("%-*s ", maxOwner, details.owner)
		fmt.Printf("%-*s ", maxGroup, details.group)

		if major, minor, ok := deviceMajorMinor(info); ok {
			fmt.Printf("%*d, %*d ", majWidth, major, minWidth, minor)
		} else {
			fmt.Printf("%*d ", sizeColWidth, info.Size())
		}
		fmt.Printf("%s ", formatTime(info.ModTime()))
		kind := ""
		if i < len(kinds) {
			kind = kinds[i]
		}
		displayName := colorizePathName(names[i], kind, colorOn, colorCodes)
		fmt.Print(displayName)

		if info.Mode()&fs.ModeSymlink != 0 {
			rawName := ""
			if i < len(rawNames) {
				rawName = rawNames[i]
			}
			linkPath := rawName
			if linkPath == "" {
				linkPath = names[i]
			}
			if basePath != "" {
				if rawName != "" {
					linkPath = basePath + "/" + rawName
				} else {
					linkPath = basePath + "/" + names[i]
				}
			}
			linkTarget, err := os.Readlink(linkPath)
			if err == nil {
				fmt.Printf(" -> %s", linkTarget)
			}
		}
		fmt.Println()
	}
}

type syntheticDirEntry struct {
	name string
	info fs.FileInfo
}

func (e syntheticDirEntry) Name() string               { return e.name }
func (e syntheticDirEntry) IsDir() bool                { return e.info.IsDir() }
func (e syntheticDirEntry) Type() fs.FileMode          { return e.info.Mode().Type() }
func (e syntheticDirEntry) Info() (fs.FileInfo, error) { return e.info, nil }

// listEntries читает директорию, сортирует ее содержимое в соответствии с активными флагами,
// а затем выводит его. Вызывает себя рекурсивно, если установлен флаг -R.
func isPermissionError(err error) bool {
	return errors.Is(err, fs.ErrPermission) || errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM)
}

func listEntries(path string, flags *Flags) bool {
	dir, err := os.Open(path)
	if err != nil {
		switch {
		case isPermissionError(err):
			fmt.Fprintf(os.Stderr, "my-ls: cannot open directory '%s': Permission denied\n", path)
			return true
		case errors.Is(err, fs.ErrNotExist):
			fmt.Fprintf(os.Stderr, "my-ls: cannot access '%s': No such file or directory\n", path)
			return false
		default:
			fmt.Fprintf(os.Stderr, "my-ls: %v\n", err)
			return false
		}
	}
	defer func() {
		if cerr := dir.Close(); cerr != nil {
			fmt.Fprintf(os.Stderr, "my-ls: failed to close %s: %v\n", path, cerr)
		}
	}()

	files, err := dir.ReadDir(-1)
	if err != nil {
		switch {
		case isPermissionError(err):
			fmt.Fprintf(os.Stderr, "my-ls: cannot open directory '%s': Permission denied\n", path)
			return true
		case errors.Is(err, fs.ErrNotExist):
			fmt.Fprintf(os.Stderr, "my-ls: cannot access '%s': No such file or directory\n", path)
			return false
		default:
			fmt.Fprintf(os.Stderr, "my-ls: %v\n", err)
			return false
		}
	}

	type fileEntry struct {
		entry os.DirEntry
		info  fs.FileInfo
	}

	colorOn := colorEnabled(flags.colorWhen)
	colorCodes := parseLSColors()

	var entries []fileEntry
	for _, file := range files {
		if !flags.a && file.Name()[0] == '.' {
			continue
		}
		info, err := file.Info()
		if err != nil {
			fmt.Fprintf(os.Stderr, "my-ls: cannot stat '%s': %v\n", file.Name(), err)
			continue
		}
		entries = append(entries, fileEntry{entry: file, info: info})
	}

	if flags.a {
		dotInfo, err := os.Lstat(path + "/.")
		if err == nil {
			entries = append(entries, fileEntry{
				entry: syntheticDirEntry{name: ".", info: dotInfo},
				info:  dotInfo,
			})
		}
		dotDotInfo, err := os.Lstat(path + "/..")
		if err == nil {
			entries = append(entries, fileEntry{
				entry: syntheticDirEntry{name: "..", info: dotDotInfo},
				info:  dotDotInfo,
			})
		}
	}

	sortFileEntries := func(entries []fileEntry, flags *Flags) {
		if len(entries) < 2 {
			return
		}
		baseLess := func(a, b fileEntry) bool {
			if flags.t {
				if a.info.ModTime().Equal(b.info.ModTime()) {
					return a.entry.Name() < b.entry.Name()
				}
				return a.info.ModTime().After(b.info.ModTime())
			}
			return a.entry.Name() < b.entry.Name()
		}
		less := baseLess
		if flags.r {
			less = func(a, b fileEntry) bool {
				return baseLess(b, a)
			}
		}

		var qsort func(int, int)
		qsort = func(left, right int) {
			i, j := left, right
			pivot := entries[(left+right)/2]
			for i <= j {
				for i <= right && less(entries[i], pivot) {
					i++
				}
				for j >= left && less(pivot, entries[j]) {
					j--
				}
				if i <= j {
					entries[i], entries[j] = entries[j], entries[i]
					i++
					j--
				}
			}
			if left < j {
				qsort(left, j)
			}
			if i < right {
				qsort(i, right)
			}
		}

		qsort(0, len(entries)-1)
	}

	sortFileEntries(entries, flags)

	if !flags.l {
		for _, e := range entries {
			name := e.entry.Name()
			displayName := name
			if flags.classify {
				displayName += classifySuffix(name, e.info)
			}
			kind := entryKind(e.entry, e.info)
			fmt.Println(colorizePathName(displayName, kind, colorOn, colorCodes))
		}
	} else {
		var totalBlocks int64
		var listingInfos []fs.FileInfo
		var listingNames []string
		var listingRawNames []string
		var listingKinds []string
		for _, e := range entries {
			name := e.entry.Name()
			displayName := name
			if flags.classify {
				displayName += classifySuffix(name, e.info)
			}
			listingInfos = append(listingInfos, e.info)
			listingNames = append(listingNames, displayName)
			listingRawNames = append(listingRawNames, name)
			listingKinds = append(listingKinds, entryKind(e.entry, e.info))
			details := getPlatformDetails(e.info)
			totalBlocks += details.blocks
		}
		// The block size for the "total" line can vary.
		// On Linux, it's typically 1024-byte blocks, while stat.Blocks is 512-byte.
		// On other systems, it might be different. This heuristic is for Linux.
		fmt.Printf("total %d\n", totalBlocks/2)
		if len(entries) > 0 {
			printLongListing(listingInfos, listingNames, listingRawNames, listingKinds, path, colorOn, colorCodes)
		}
	}

	hadPermissionError := false
	if flags.R {
		for _, e := range entries {
			if e.info.IsDir() && e.entry.Name() != "." && e.entry.Name() != ".." {
				newPath := strings.TrimRight(path, "/") + "/" + e.entry.Name()
				fmt.Printf("\n%s:\n", newPath)
				if listEntries(newPath, flags) {
					hadPermissionError = true
				}
			}
		}
	}
	return hadPermissionError
}

// main является точкой входа в программу. Она организует парсинг аргументов,
// разделение файлов и директорий и вызов соответствующих функций для их вывода.
func main() {
	flags, paths := parseArgs(os.Args[1:])

	var fileArgs []string
	var dirArgs []string
	var invalidPaths []string
	var permissionPaths []string
	var notDirPaths []string
	hadNotDirError := false
	hadPermissionError := false

	for _, path := range paths {
		info, err := os.Lstat(path)
		if err != nil {
			switch {
			case isPermissionError(err):
				permissionPaths = append(permissionPaths, path)
				hadPermissionError = true
			case strings.HasSuffix(path, "/") && errors.Is(err, syscall.ENOTDIR):
				notDirPaths = append(notDirPaths, path)
				hadNotDirError = true
			default:
				invalidPaths = append(invalidPaths, path)
			}
			continue
		}

		if strings.HasSuffix(path, "/") {
			if info.IsDir() {
				dirArgs = append(dirArgs, path)
				continue
			}
			if info.Mode()&fs.ModeSymlink != 0 {
				statInfo, err := os.Stat(path)
				if err == nil && statInfo.IsDir() {
					dirArgs = append(dirArgs, path)
					continue
				}
				if err != nil {
					if isPermissionError(err) {
						permissionPaths = append(permissionPaths, path)
						hadPermissionError = true
						continue
					}
					if !errors.Is(err, syscall.ENOTDIR) {
						invalidPaths = append(invalidPaths, path)
						continue
					}
				}
			}
			notDirPaths = append(notDirPaths, path)
			hadNotDirError = true
			continue
		}

		isDir := info.IsDir()
		if !flags.l && info.Mode()&fs.ModeSymlink != 0 {
			statInfo, err := os.Stat(path)
			if err == nil && statInfo.IsDir() {
				isDir = true
			}
		}

		if isDir {
			dirArgs = append(dirArgs, path)
		} else {
			fileArgs = append(fileArgs, path)
		}
	}

	sortStrings(invalidPaths)
	for _, path := range invalidPaths {
		fmt.Fprintf(os.Stderr, "my-ls: cannot access '%s': No such file or directory\n", path)
	}

	sortStrings(permissionPaths)
	for _, path := range permissionPaths {
		fmt.Fprintf(os.Stderr, "my-ls: cannot access '%s': Permission denied\n", path)
	}

	sortStrings(notDirPaths)
	for _, path := range notDirPaths {
		fmt.Fprintf(os.Stderr, "my-ls: cannot access '%s': Not a directory\n", path)
	}

	sortStrings(fileArgs)
	sortStrings(dirArgs)

	if len(fileArgs) > 0 {
		colorOn := colorEnabled(flags.colorWhen)
		colorCodes := parseLSColors()
		if flags.l {
			var fileInfos []fs.FileInfo
			var fileKinds []string
			var fileNames []string
			var fileRawNames []string
			for _, name := range fileArgs {
				info, _ := os.Lstat(name)
				displayName := name
				if flags.classify {
					displayName += classifySuffix(name, info)
				}
				fileInfos = append(fileInfos, info)
				fileKinds = append(fileKinds, infoKind(name, info))
				fileNames = append(fileNames, displayName)
				fileRawNames = append(fileRawNames, name)
			}
			printLongListing(fileInfos, fileNames, fileRawNames, fileKinds, "", colorOn, colorCodes)
		} else {
			for _, name := range fileArgs {
				info, _ := os.Lstat(name)
				displayName := name
				if flags.classify {
					displayName += classifySuffix(name, info)
				}
				kind := infoKind(name, info)
				fmt.Println(colorizePathName(displayName, kind, colorOn, colorCodes))
			}
		}
	}

	if len(fileArgs) > 0 && len(dirArgs) > 0 {
		fmt.Println()
	}

	for i, dir := range dirArgs {
		if len(fileArgs)+len(dirArgs) > 1 || flags.R {
			fmt.Printf("%s:\n", dir)
		}
		if listEntries(dir, flags) {
			hadPermissionError = true
		}
		if i < len(dirArgs)-1 {
			fmt.Println()
		}
	}

	if hadNotDirError || hadPermissionError {
		os.Exit(1)
	}
}
