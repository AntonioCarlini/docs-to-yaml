
package main

import (
	"flag"
	"fmt"
	"os"

	"docs-to-yaml/internal/cachecheck"
)

func main() {
	md5Filename := flag.String(
		"md5",
		"cache/md5.store",
		"MD5 cache filename",
	)
	fileSizeFilename := flag.String(
		"filesize",
		"cache/filesize.store",
		"file-size cache filename",
	)
	level := flag.Int(
		"level",
		1,
		"checking level: 1, 2 or 3",
	)
	flag.Parse()

	if *level < 1 || *level > 3 {
		fmt.Fprintln(os.Stderr, "level must be 1, 2 or 3")
		os.Exit(2)
	}

	result := cachecheck.Check(*md5Filename, *fileSizeFilename, *level)

	fmt.Printf("MD5 entries:      %d\n", result.MD5Entries)
	fmt.Printf("File-size entries: %d\n", result.FileSizeEntries)

	errorCount := 0
	for _, issue := range result.Issues {
		if issue.Level > *level {
			continue
		}

		fmt.Printf("Level %d [%s]: %s\n",
			issue.Level, issue.Kind, issue.Message)

		if issue.Level == 1 {
			errorCount++
		}
	}

	if *level == 2 && result.SuppressedGroups > 0 {
		fmt.Printf(
			"Suppressed %d duplicate MD5 group(s) with matching filenames.\n",
			result.SuppressedGroups,
		)
	}

	fmt.Printf("Level 1 errors: %d\n", errorCount)

	if errorCount > 0 {
		os.Exit(1)
	}
}
