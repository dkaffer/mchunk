package main

import (
	"crypto/sha1"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
)

// Chunk is one Markdown section, or one slice of an oversized section, as it
// appears in the JSONL stream. Offsets are byte offsets into the source file
// and are half open: StartByte is included, EndByte is not.
type Chunk struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	Heading   string `json:"heading"`
	Level     int    `json:"level"`
	StartByte int    `json:"start_byte"`
	EndByte   int    `json:"end_byte"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	Chars     int    `json:"chars"`
	Text      string `json:"text"`
}

var headingRE = regexp.MustCompile(`^(#{1,6})[ \t]+(\S.*?)[ \t]*$`)

type srcLine struct {
	start int
	end   int
	text  string
}

func scanLines(data []byte) []srcLine {
	lines := make([]srcLine, 0, 64)
	start := 0
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			lines = append(lines, srcLine{start: start, end: i + 1, text: string(data[start:i])})
			start = i + 1
		}
	}
	if start < len(data) {
		lines = append(lines, srcLine{start: start, end: len(data), text: string(data[start:])})
	}
	return lines
}

// parseHeading reports the ATX level and title of a heading line. Closing
// hashes are stripped, matching what CommonMark calls the closing sequence.
func parseHeading(line string) (int, string, bool) {
	m := headingRE.FindStringSubmatch(line)
	if m == nil {
		return 0, "", false
	}
	text := strings.TrimSpace(strings.TrimRight(m[2], "#"))
	return len(m[1]), text, true
}

// span is a half open range of line indexes that belongs to one chunk.
type span struct {
	from    int
	to      int
	level   int
	heading string
}

func splitSections(lines []srcLine) []span {
	spans := make([]span, 0, 16)
	cur := span{}
	open := false
	for i, ln := range lines {
		level, text, ok := parseHeading(ln.text)
		if !ok {
			continue
		}
		if open {
			cur.to = i
			spans = append(spans, cur)
		} else if i > 0 {
			spans = append(spans, span{from: 0, to: i})
		}
		cur = span{from: i, to: len(lines), level: level, heading: text}
		open = true
	}
	if open {
		spans = append(spans, cur)
	} else if len(lines) > 0 {
		spans = append(spans, span{from: 0, to: len(lines)})
	}
	return spans
}

// sliceSpan packs lines into pieces of at most maxChars characters. It prefers
// to cut on a blank line so paragraphs stay whole, and falls back to a plain
// line boundary when a single paragraph is already too long.
func sliceSpan(lines []srcLine, sp span, maxChars int) []span {
	out := make([]span, 0, 4)
	start := sp.from
	size := 0
	lastBlank := -1
	for i := sp.from; i < sp.to; i++ {
		width := len(lines[i].text) + 1
		if size+width > maxChars && i > start {
			cut := i
			if lastBlank >= start {
				cut = lastBlank + 1
			}
			out = append(out, span{from: start, to: cut, level: sp.level, heading: sp.heading})
			start = cut
			size = 0
			lastBlank = -1
			i = cut - 1
			continue
		}
		size += width
		if strings.TrimSpace(lines[i].text) == "" {
			lastBlank = i
		}
	}
	if start < sp.to {
		out = append(out, span{from: start, to: sp.to, level: sp.level, heading: sp.heading})
	}
	return out
}

// ChunkDocument turns a Markdown byte slice into ordered chunks. A non positive
// maxChars falls back to the CLI default so library callers cannot loop.
func ChunkDocument(source string, data []byte, maxChars int) []Chunk {
	if maxChars <= 0 {
		maxChars = 1500
	}
	lines := scanLines(data)
	chunks := make([]Chunk, 0, 16)
	for _, sec := range splitSections(lines) {
		for _, part := range sliceSpan(lines, sec, maxChars) {
			startByte := lines[part.from].start
			endByte := lines[part.to-1].end
			text := string(data[startByte:endByte])
			chunks = append(chunks, Chunk{
				ID:        chunkID(source, startByte),
				Source:    source,
				Heading:   part.heading,
				Level:     part.level,
				StartByte: startByte,
				EndByte:   endByte,
				StartLine: part.from + 1,
				EndLine:   part.to,
				Chars:     len(text),
				Text:      text,
			})
		}
	}
	return chunks
}

func chunkID(source string, offset int) string {
	sum := sha1.Sum([]byte(source + ":" + strconv.Itoa(offset)))
	return hex.EncodeToString(sum[:])[:12]
}
