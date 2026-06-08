# md-mcp

A standalone Go MCP server that exposes markdown editing and navigation tools over stdio. Works with Claude Code and any other MCP-compatible client.

## Tools

| Tool | Description |
| --- | --- |
| `md-headings` | List all headings in a file with level and line number |
| `md-section-read` | Extract a section by heading name |
| `md-section-replace` | Replace a section by heading name |
| `md-heading-renumber` | Renumber all headings sequentially per level (idempotent) |
| `md-heading-promote` | Promote a heading by one level at a given line |
| `md-heading-demote` | Demote a heading by one level at a given line |
| `md-table-format` | Align all tables by padding columns to maximum width |
| `md-insert-table` | Insert a skeleton table at a given position |
| `md-link-validate` | Validate all internal links and anchors |
| `md-tasklist-toggle` | Toggle task list checkboxes (one line or all) |

All tools accept absolute paths to `.md` files only. All write operations are atomic (temp file + rename).

## Build

```sh
go build -o md-mcp ./cmd/md-mcp/
```

## Test

```sh
go test ./...
```

## Claude Code Configuration

Add to your Claude Code MCP settings:

```json
{
  "mcpServers": {
    "md-mcp": {
      "command": "/path/to/md-mcp",
      "args": []
    }
  }
}
```

## Tool Reference

### `md-headings`

Returns a JSON array of all headings in document order. Headings inside fenced code blocks are excluded.

```json
[{"level": 2, "text": "Installation", "line_number": 5}]
```

### `md-section-read`

Extracts the section starting at the named heading (case-insensitive) through the next heading of equal or shallower depth, or end of file. Returns the full text including the heading line.

### `md-section-replace`

Replaces a section by name. The `content` parameter must include the heading line.

### `md-heading-renumber`

Assigns sequential numbers to headings per level (H1s get 1, 2, 3; H2s under each H1 restart at 1). Strips any existing numeric prefix before renumbering, making it idempotent.

### `md-heading-promote` / `md-heading-demote`

Promote or demote the heading at the given 1-indexed line number. Returns an error if the line is inside a code fence, not a heading, or already at the limit (H1/H6).

### `md-table-format`

Pads each column to its maximum cell width. Malformed tables are skipped silently.

### `md-insert-table`

Inserts a skeleton table with `Column N` headers and empty data rows.

- `position=0`: insert before the first line
- `position=N`: insert after line N
- omit `position`: append to end

### `md-link-validate`

Validates all inline `[text](target)` and reference-style `[text][ref]` links. External URLs (`http://`, `https://`) are skipped. Returns a JSON object:

```json
{
  "issues": [
    {
      "line_number": 12,
      "link_text": "Setup",
      "link_target": "setup.md#install",
      "issue_type": "missing-anchor",
      "description": "anchor not found in setup.md: #install"
    }
  ],
  "message": "Found 1 issue(s)"
}
```

Anchor checking for cross-file links (`other.md#section`) is performed against the target file's headings, not the source file.

### `md-tasklist-toggle`

Toggles `[ ]` ↔ `[x]` checkboxes. Without `line_number`, toggles all items in the file, skipping items inside fenced code blocks.
