# mchunk

Chunk Markdown by ATX headings and emit JSONL. Offsets are byte based so every
record can be traced back to the exact span of the source file it came from.

```
go run . docs/ --max-chars 1500
```
