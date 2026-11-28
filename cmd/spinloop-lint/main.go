// Command spinloop-lint lints Spinloop files — and the engine presets they
// reference — against the dialect the spinloop CLI speaks. It is offline and
// reports every problem it finds, one finding per line, and exits non-zero
// when it finds any.
//
// Usage:
//
//	spinloop-lint [flags] <path>...
//
// Each path is a Spinloop file or a directory. A directory is walked
// recursively for files named Spinloop. A Spinloop file lints its referenced
// preset file too.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spinloop-ai/spinloop-lint/internal/finding"
	"github.com/spinloop-ai/spinloop-lint/internal/lint"
)

// version is stamped at release time via -ldflags "-X main.version=vX.Y.Z".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("spinloop-lint", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	showVersion := fs.Bool("version", false, "print version and exit")
	fs.Usage = usage
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Printf("spinloop-lint %s\n", version)
		return 0
	}

	paths := fs.Args()
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "spinloop-lint: no paths given")
		fmt.Fprintln(os.Stderr, "usage: spinloop-lint [flags] <path>...")
		return 2
	}

	// Collect the Spinloop files to lint, deduplicated and sorted.
	files, err := collect(paths)
	if err != nil {
		fmt.Fprintf(os.Stderr, "spinloop-lint: %s\n", err)
		return 2
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "spinloop-lint: no Spinloop files found")
		return 2
	}

	var findings []finding.Finding
	for _, file := range files {
		findings = append(findings, lint.LintSpinloop(file)...)
	}

	if len(findings) == 0 {
		fmt.Printf("%s: clean (%d file(s))\n", "spinloop-lint", len(files))
		return 0
	}
	fmt.Print(finding.Render(findings))
	return 1
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: spinloop-lint [flags] <path>...")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Lints Spinloop files — and the engine presets they reference — against")
	fmt.Fprintln(os.Stderr, "the dialect the spinloop CLI speaks.")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Each path is a Spinloop file or a directory. A directory is walked")
	fmt.Fprintln(os.Stderr, "recursively for files named Spinloop. A Spinloop file lints its")
	fmt.Fprintln(os.Stderr, "referenced preset file too.")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "flags:")
	fmt.Fprintln(os.Stderr, "  -version   print version and exit")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "exit codes: 0 clean, 1 problems found, 2 invocation or IO error")
}

// collect resolves the given paths to the Spinloop files to lint. A file path
// lints that file; a directory path walks the tree for files named Spinloop.
func collect(paths []string) ([]string, error) {
	seen := map[string]bool{}
	var files []string
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("cannot stat %s: %s", path, err)
		}
		if !info.IsDir() {
			if !seen[path] {
				seen[path] = true
				files = append(files, path)
			}
			continue
		}
		err = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				// Skip hidden directories (.git, .opencode, …) and the like.
				if p != path && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Name() != "Spinloop" {
				return nil
			}
			if !seen[p] {
				seen[p] = true
				files = append(files, p)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("cannot walk %s: %s", path, err)
		}
	}
	sort.Strings(files)
	return files, nil
}
