# mchunk

Chunk Markdown files by ATX headings and print one JSON object per chunk, so a
retrieval pipeline can map every span back to a byte range in the source file.

Each record carries `source`, `heading`, `level`, `start_byte`, `end_byte`,
`start_line`, `end_line`, `chars` and the raw `text`.

```
go run . docs/ --max-chars 1500 > chunks.jsonl
```

Sections longer than `--max-chars` are split on blank lines; headings, offsets
and line numbers survive the split. Directories are walked recursively and
`.git` is skipped.

Run the tests with `go test ./...`.
