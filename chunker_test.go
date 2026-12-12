package main

import (
	"strings"
	"testing"
)

const sampleDoc = "# Alpha\n\nfirst paragraph\n\n## Beta\n\nsecond paragraph\n"

func TestChunkDocumentSplitsOnHeadings(t *testing.T) {
	chunks := ChunkDocument("doc.md", []byte(sampleDoc), 1500)
	if len(chunks) != 2 {
		t.Fatalf("want 2 chunks, got %d", len(chunks))
	}
	if chunks[0].Heading != "Alpha" || chunks[0].Level != 1 {
		t.Fatalf("unexpected first heading: %+v", chunks[0])
	}
	if chunks[1].Heading != "Beta" || chunks[1].Level != 2 {
		t.Fatalf("unexpected second heading: %+v", chunks[1])
	}
	if chunks[0].StartByte != 0 || chunks[0].StartLine != 1 {
		t.Fatalf("first chunk should start at the top of the file")
	}
	if chunks[1].StartByte != chunks[0].EndByte {
		t.Fatalf("chunks are not adjacent: %d then %d", chunks[0].EndByte, chunks[1].StartByte)
	}
}

func TestParseHeadingTrimsClosingHashes(t *testing.T) {
	level, text, ok := parseHeading("## Beta ##")
	if !ok {
		t.Fatal("want the heading recognised")
	}
	if level != 2 || text != "Beta" {
		t.Fatalf("unexpected heading: level %d text %q", level, text)
	}
	if _, _, ok := parseHeading("####### too deep"); ok {
		t.Fatal("seven hashes should not be a heading")
	}
}

func TestChunkDocumentRecordsExactText(t *testing.T) {
	for _, chunk := range ChunkDocument("doc.md", []byte(sampleDoc), 1500) {
		if got := sampleDoc[chunk.StartByte:chunk.EndByte]; got != chunk.Text {
			t.Fatalf("offset mismatch for %q", chunk.Heading)
		}
		if chunk.Chars != len(chunk.Text) {
			t.Fatalf("chars field disagrees with text length for %q", chunk.Heading)
		}
	}
}

func TestChunkDocumentSplitsLongSection(t *testing.T) {
	var doc strings.Builder
	doc.WriteString("# Big\n\n")
	for i := 0; i < 12; i++ {
		doc.WriteString("a paragraph line that keeps going for a while\n\n")
	}
	chunks := ChunkDocument("big.md", []byte(doc.String()), 120)
	if len(chunks) < 2 {
		t.Fatalf("want the section split, got %d chunk(s)", len(chunks))
	}
	for _, chunk := range chunks {
		if chunk.Chars > 120 {
			t.Fatalf("chunk of %d chars exceeds the limit", chunk.Chars)
		}
		if chunk.Heading != "Big" || chunk.Level != 1 {
			t.Fatalf("split chunk lost its heading: %+v", chunk)
		}
	}
}

func TestChunkDocumentEmptyInput(t *testing.T) {
	if got := ChunkDocument("empty.md", nil, 1500); len(got) != 0 {
		t.Fatalf("want no chunks, got %d", len(got))
	}
}

func TestChunkIDsAreStable(t *testing.T) {
	first := ChunkDocument("doc.md", []byte(sampleDoc), 1500)
	second := ChunkDocument("doc.md", []byte(sampleDoc), 1500)
	if len(first[0].ID) != 12 {
		t.Fatalf("want a 12 character id, got %q", first[0].ID)
	}
	if first[0].ID != second[0].ID {
		t.Fatalf("chunk ids are not stable: %q vs %q", first[0].ID, second[0].ID)
	}
}
