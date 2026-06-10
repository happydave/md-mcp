// Command md-mcp is a standalone MCP server exposing markdown editing and navigation
// tools over stdio. Build: `go build -o md-mcp .` Register the binary in an MCP client
// (see README). All tools take absolute paths to .md files; writes are atomic.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/happydave/md-mcp/internal/markdown"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// out is the uniform structured result. Free-form/JSON payloads ride in Result.
type out struct {
	Result string `json:"result"`
}

func ok(s string) (*mcp.CallToolResult, out, error) { return nil, out{Result: s}, nil }

// fail returns a tool-execution error the model can see and react to (isError), not a
// JSON-RPC protocol error.
func fail(err error) (*mcp.CallToolResult, out, error) {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
	}, out{}, nil
}

type pathIn struct {
	Path string `json:"path" jsonschema:"absolute path to a .md file"`
}
type sectionIn struct {
	Path    string `json:"path" jsonschema:"absolute path to a .md file"`
	Heading string `json:"heading" jsonschema:"heading text (case-insensitive)"`
}
type sectionContentIn struct {
	Path    string `json:"path" jsonschema:"absolute path to a .md file"`
	Heading string `json:"heading" jsonschema:"heading text (case-insensitive)"`
	Content string `json:"content" jsonschema:"markdown content"`
}
type sectionMoveIn struct {
	SourcePath string `json:"source_path" jsonschema:"absolute path to the source .md file"`
	Heading    string `json:"heading" jsonschema:"heading text of the section to move"`
	DestPath   string `json:"dest_path" jsonschema:"absolute path to the destination .md file"`
}
type frontmatterIn struct {
	Path  string `json:"path" jsonschema:"absolute path to a .md file"`
	Key   string `json:"key" jsonschema:"top-level YAML frontmatter key"`
	Value string `json:"value" jsonschema:"value to set (written verbatim)"`
}
type lineIn struct {
	Path       string `json:"path" jsonschema:"absolute path to a .md file"`
	LineNumber int    `json:"line_number" jsonschema:"1-indexed line number of the heading"`
}
type toggleIn struct {
	Path       string `json:"path" jsonschema:"absolute path to a .md file"`
	LineNumber *int   `json:"line_number,omitempty" jsonschema:"1-indexed line; omit to toggle all items"`
}
type insertTableIn struct {
	Path      string `json:"path" jsonschema:"absolute path to a .md file"`
	Rows      int    `json:"rows" jsonschema:"number of data rows"`
	Columns   int    `json:"columns" jsonschema:"number of columns"`
	Position  *int   `json:"position,omitempty" jsonschema:"insert position 0 before the first line N after line N or omit to append"`
	HasHeader bool   `json:"has_header,omitempty" jsonschema:"include a header row"`
}

func main() {
	logger := log.New(os.Stderr, "md-mcp: ", log.LstdFlags)
	s := mcp.NewServer(&mcp.Implementation{Name: "md-mcp", Version: "0.2.0"}, nil)

	mcp.AddTool(s, &mcp.Tool{Name: "md-headings",
		Description: "List all headings (level, text, 1-indexed line) as JSON. Excludes code fences."},
		func(_ context.Context, _ *mcp.CallToolRequest, in pathIn) (*mcp.CallToolResult, out, error) {
			hs, err := markdown.ListHeadings(in.Path)
			if err != nil {
				return fail(err)
			}
			b, _ := json.Marshal(hs)
			return ok(string(b))
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-section-read",
		Description: "Read a section by heading name, through the next heading of equal or shallower depth."},
		func(_ context.Context, _ *mcp.CallToolRequest, in sectionIn) (*mcp.CallToolResult, out, error) {
			sec, err := markdown.ReadSection(in.Path, in.Heading)
			if err != nil {
				return fail(err)
			}
			return ok(sec)
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-section-replace",
		Description: "Replace a section by heading name. The content must include the heading line."},
		func(_ context.Context, _ *mcp.CallToolRequest, in sectionContentIn) (*mcp.CallToolResult, out, error) {
			if err := markdown.ReplaceSection(in.Path, in.Heading, in.Content); err != nil {
				return fail(err)
			}
			return ok(fmt.Sprintf("replaced section %q in %s", in.Heading, in.Path))
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-section-append",
		Description: "Append content to the end of a named section (after its last non-blank line, before the next heading) — for adding a list item or paragraph without replacing the whole section."},
		func(_ context.Context, _ *mcp.CallToolRequest, in sectionContentIn) (*mcp.CallToolResult, out, error) {
			if err := markdown.AppendToSection(in.Path, in.Heading, in.Content); err != nil {
				return fail(err)
			}
			return ok(fmt.Sprintf("appended to section %q in %s", in.Heading, in.Path))
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-section-move",
		Description: "Move a section (by heading) from one .md file to the end of another. Non-atomic across files: writes the destination first, then removes from the source (an interrupted move leaves a duplicate, never a loss)."},
		func(_ context.Context, _ *mcp.CallToolRequest, in sectionMoveIn) (*mcp.CallToolResult, out, error) {
			if err := markdown.MoveSection(in.SourcePath, in.Heading, in.DestPath); err != nil {
				return fail(err)
			}
			return ok(fmt.Sprintf("moved section %q from %s to %s", in.Heading, in.SourcePath, in.DestPath))
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-frontmatter-set",
		Description: "Set a top-level YAML frontmatter key (updates in place, inserts the field, or creates the block). For flipping a spec's status, date, etc."},
		func(_ context.Context, _ *mcp.CallToolRequest, in frontmatterIn) (*mcp.CallToolResult, out, error) {
			if err := markdown.SetFrontmatter(in.Path, in.Key, in.Value); err != nil {
				return fail(err)
			}
			return ok(fmt.Sprintf("set frontmatter %s=%q in %s", in.Key, in.Value, in.Path))
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-heading-renumber",
		Description: "Renumber all headings sequentially per level (idempotent). Returns the count changed."},
		func(_ context.Context, _ *mcp.CallToolRequest, in pathIn) (*mcp.CallToolResult, out, error) {
			n, err := markdown.RenumberHeadings(in.Path)
			if err != nil {
				return fail(err)
			}
			return ok(fmt.Sprintf("renumbered %d heading(s)", n))
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-heading-promote",
		Description: "Promote (one level shallower) the heading at the given 1-indexed line."},
		func(_ context.Context, _ *mcp.CallToolRequest, in lineIn) (*mcp.CallToolResult, out, error) {
			if err := markdown.PromoteHeading(in.Path, in.LineNumber); err != nil {
				return fail(err)
			}
			return ok(fmt.Sprintf("promoted heading at line %d", in.LineNumber))
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-heading-demote",
		Description: "Demote (one level deeper) the heading at the given 1-indexed line."},
		func(_ context.Context, _ *mcp.CallToolRequest, in lineIn) (*mcp.CallToolResult, out, error) {
			if err := markdown.DemoteHeading(in.Path, in.LineNumber); err != nil {
				return fail(err)
			}
			return ok(fmt.Sprintf("demoted heading at line %d", in.LineNumber))
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-table-format",
		Description: "Align all tables by padding columns to their maximum width. Returns the count formatted."},
		func(_ context.Context, _ *mcp.CallToolRequest, in pathIn) (*mcp.CallToolResult, out, error) {
			n, err := markdown.FormatTables(in.Path)
			if err != nil {
				return fail(err)
			}
			return ok(fmt.Sprintf("formatted %d table(s)", n))
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-insert-table",
		Description: "Insert a skeleton table at a position (0=before first line, N=after line N, omit=append). Returns the insertion line."},
		func(_ context.Context, _ *mcp.CallToolRequest, in insertTableIn) (*mcp.CallToolResult, out, error) {
			n, err := markdown.InsertTable(in.Path, in.Rows, in.Columns, in.Position, in.HasHeader)
			if err != nil {
				return fail(err)
			}
			return ok(fmt.Sprintf("inserted table at line %d", n))
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-link-validate",
		Description: "Validate all internal links and anchors. Returns JSON of any issues."},
		func(_ context.Context, _ *mcp.CallToolRequest, in pathIn) (*mcp.CallToolResult, out, error) {
			res, err := markdown.ValidateLinks(in.Path)
			if err != nil {
				return fail(err)
			}
			return ok(res)
		})

	mcp.AddTool(s, &mcp.Tool{Name: "md-tasklist-toggle",
		Description: "Toggle task-list checkboxes — one line (line_number) or all (omit it). Returns the count toggled."},
		func(_ context.Context, _ *mcp.CallToolRequest, in toggleIn) (*mcp.CallToolResult, out, error) {
			line := 0
			if in.LineNumber != nil {
				line = *in.LineNumber
			}
			n, err := markdown.ToggleTaskList(in.Path, line)
			if err != nil {
				return fail(err)
			}
			return ok(fmt.Sprintf("toggled %d checkbox(es)", n))
		})

	if err := s.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		logger.Fatalf("server.Run: %v", err)
	}
}
