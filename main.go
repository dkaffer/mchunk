package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// usageError marks problems with the invocation, which exit with status 2.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "mchunk:", err)
		os.Exit(exitCode(err))
	}
}

func run(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("mchunk", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	maxChars := flags.Int("max-chars", 1500, "maximum characters per chunk")
	minChars := flags.Int("min-chars", 0, "drop chunks shorter than this")
	out := flags.String("out", "-", "output path, - for stdout")
	exts := flags.String("ext", ".md,.markdown", "comma separated extensions to read")
	if err := flags.Parse(args); err != nil {
		return usageError{err.Error()}
	}
	if *maxChars <= 0 {
		return usageError{"-max-chars must be positive"}
	}
	if flags.NArg() == 0 {
		return usageError{"no input paths given"}
	}
	files, err := collectFiles(flags.Args(), splitExts(*exts))
	if err != nil {
		return err
	}

	writer := stdout
	if *out != "-" {
		f, err := os.Create(*out)
		if err != nil {
			return err
		}
		defer f.Close()
		writer = f
	}

	buffered := bufio.NewWriter(writer)
	defer buffered.Flush()
	encoder := json.NewEncoder(buffered)
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, chunk := range ChunkDocument(path, data, *maxChars) {
			if chunk.Chars < *minChars {
				continue
			}
			if err := encoder.Encode(chunk); err != nil {
				return err
			}
		}
	}
	return nil
}

func collectFiles(paths []string, exts []string) ([]string, error) {
	files := make([]string, 0, 16)
	for _, root := range paths {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			files = append(files, root)
			continue
		}
		walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if entry.Name() == ".git" {
					return fs.SkipDir
				}
				return nil
			}
			if hasExt(path, exts) {
				files = append(files, path)
			}
			return nil
		})
		if walkErr != nil {
			return nil, walkErr
		}
	}
	sort.Strings(files)
	return files, nil
}

func hasExt(path string, exts []string) bool {
	got := strings.ToLower(filepath.Ext(path))
	for _, want := range exts {
		if got == want {
			return true
		}
	}
	return false
}

func splitExts(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.ToLower(strings.TrimSpace(part))
		if part == "" {
			continue
		}
		if !strings.HasPrefix(part, ".") {
			part = "." + part
		}
		out = append(out, part)
	}
	return out
}

// exitCode maps an error to the process status: 2 for bad flags, 1 otherwise.
func exitCode(err error) int {
	var usage usageError
	if errors.As(err, &usage) {
		return 2
	}
	return 1
}
