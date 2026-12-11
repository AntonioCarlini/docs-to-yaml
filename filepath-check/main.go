package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"docs-to-yaml/internal/validate"
)

type fileTree struct {
	root  string
	scope string
}

func main() {
	os.Exit(run())
}

func run() int {
	treeRoot := flag.String("tree-root", "", "Root directory of the file tree")
	scope := flag.String("scope", "", "File tree scope: local or archive")
	flag.Parse()

	if *treeRoot == "" {
		fmt.Fprintln(os.Stderr, "ERROR: --tree-root is required")
		return 2
	}

	if *scope != "local" && *scope != "archive" {
		fmt.Fprintln(os.Stderr, "ERROR: --scope must be either local or archive")
		return 2
	}

	root, err := filepath.Abs(*treeRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: cannot resolve tree root: %v\n", err)
		return 2
	}

	info, err := os.Stat(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: cannot access tree root %q: %v\n", root, err)
		return 2
	}

	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "ERROR: tree root %q is not a directory\n", root)
		return 2
	}

	tree := fileTree{
		root:  root,
		scope: *scope,
	}

	errors, warnings := tree.check()

	fmt.Printf("\nChecks completed: %d error(s), %d warning(s)\n",
		errors, warnings)

	if errors > 0 {
		return 1
	}

	return 0
}

func (tree fileTree) check() (int, int) {
	var errors int
	var warnings int

	duplicateFiles := make(map[string][]string)

	err := filepath.WalkDir(tree.root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			fmt.Fprintf(os.Stderr, "ERROR: cannot inspect %q: %v\n", path, walkErr)
			errors++
			return nil
		}

		if path == tree.root {
			return nil
		}

		name := entry.Name()

		if err := validate.ValidateFilename(name); err != nil {
			fmt.Printf("ERROR: %s: %v\n", tree.relativePath(path), err)
			errors++
		}

		if entry.IsDir() {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: cannot inspect %q: %v\n", path, err)
			errors++
			return nil
		}

		if !info.Mode().IsRegular() || tree.isMetadataFile(path) {
			return nil
		}

		duplicateFiles[name] = append(
			duplicateFiles[name],
			tree.relativePath(path),
		)

		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: cannot walk tree: %v\n", err)
		errors++
	}

	warnings += checkDuplicateFilenames(duplicateFiles)

	return errors, warnings
}

// checkDuplicateFilenames reports filenames that occur more than once.
//
// This is a separate check so that it can easily be removed or disabled
// without affecting filename or path validation.
func checkDuplicateFilenames(files map[string][]string) int {
	var warnings int

	names := make([]string, 0, len(files))
	for name := range files {
		if len(files[name]) > 1 {
			names = append(names, name)
		}
	}

	sort.Strings(names)

	for _, name := range names {
		paths := files[name]
		sort.Strings(paths)

		fmt.Printf("WARNING: filename %q occurs more than once:\n", name)
		for _, path := range paths {
			fmt.Printf("  %s\n", path)
		}

		warnings++
	}

	return warnings
}

// isMetadataFile reports whether a file is metadata rather than a document.
func (tree fileTree) isMetadataFile(path string) bool {
	relative := tree.relativePath(path)

	if tree.scope == "local" {
		return relative == "index.csv" || relative == "index.yaml"
	}

	if relative == "index.htm" ||
		relative == "index.pdf" ||
		relative == "md5sums" {
		return true
	}

	return strings.HasPrefix(relative, "metadata/")
}

func (tree fileTree) relativePath(path string) string {
	relative, err := filepath.Rel(tree.root, path)
	if err != nil {
		return path
	}

	return filepath.ToSlash(relative)
}
