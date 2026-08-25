package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeDoc(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestRunEmitsOneJSONObjectPerChunk(t *testing.T) {
	dir := t.TempDir()
	writeDoc(t, dir, "a.md", "# One\n\nalpha\n\n## Two\n\nbeta\n")
	writeDoc(t, dir, "b.markdown", "# Three\n\ngamma\n")
	writeDoc(t, dir, "notes.txt", "ignored\n")

	var buf bytes.Buffer
	if err := run([]string{"--max-chars", "1500", dir}, &buf); err != nil {
		t.Fatalf("run: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("want 3 records, got %d", len(lines))
	}
	var first Chunk
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatalf("decode record: %v", err)
	}
	if first.Heading != "One" || first.Level != 1 || first.StartLine != 1 {
		t.Fatalf("unexpected first record: %+v", first)
	}
}

func TestRunWritesToOutFile(t *testing.T) {
	dir := t.TempDir()
	writeDoc(t, dir, "a.md", "# One\n\nbody\n")
	out := filepath.Join(dir, "chunks.jsonl")

	var buf bytes.Buffer
	if err := run([]string{"--out", out, dir}, &buf); err != nil {
		t.Fatalf("run: %v", err)
	}
	if buf.Len() != 0 {
		t.Fatal("stdout should stay empty when --out is set")
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !strings.Contains(string(data), "\"heading\":\"One\"") {
		t.Fatalf("unexpected output: %s", data)
	}
}

func TestRunRejectsBadFlags(t *testing.T) {
	cases := [][]string{
		{"--max-chars", "0", "."},
		{"--nope"},
		{},
	}
	for _, args := range cases {
		var buf bytes.Buffer
		err := run(args, &buf)
		var usage usageError
		if !errors.As(err, &usage) {
			t.Fatalf("args %v: want usage error, got %v", args, err)
		}
		if exitCode(err) != 2 {
			t.Fatalf("args %v: want exit code 2, got %d", args, exitCode(err))
		}
	}
}

func TestRunMissingPathExitsOne(t *testing.T) {
	var buf bytes.Buffer
	err := run([]string{filepath.Join(t.TempDir(), "absent")}, &buf)
	if err == nil {
		t.Fatal("want an error for a missing path")
	}
	if exitCode(err) != 1 {
		t.Fatalf("want exit code 1, got %d", exitCode(err))
	}
}
