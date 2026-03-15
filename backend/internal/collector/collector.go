// Package collector fetches family-friendly activities from RedNote via MCP.
package collector

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode"

	"github.com/lain/reddy/backend/internal/models"
	"github.com/lain/reddy/backend/internal/store"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// searchQueries are the keywords sent to RedNote to find relevant activities.
// Mix of English and Chinese to improve coverage on the platform.
var searchQueries = []string{
	"toddler activities Palo Alto",
	"kids activities Bay Area",
	"family activities Silicon Valley",
	"palo alto children museum",
	"bay area toddler play",
	"宝宝活动 湾区",
	"亲子活动 帕罗奥图",
	"小朋友 硅谷 活动",
}

// bayAreaKeywords are location signals used to filter out off-topic results.
var bayAreaKeywords = []string{
	"palo alto", "bay area", "silicon valley", "san jose", "san francisco",
	"sunnyvale", "mountain view", "cupertino", "menlo park", "redwood city",
	"stanford", "sf", "oakland", "berkeley", "fremont", "milpitas",
	"湾区", "硅谷", "帕罗奥图", "旧金山",
}

// Run executes the collection pipeline: search RedNote → filter → store.
func Run(ctx context.Context, st *store.Store, mcpCommand string, mcpArgs []string) error {
	log.Printf("starting collector with command: %s %v", mcpCommand, mcpArgs)

	c, err := client.NewStdioMCPClient(mcpCommand, nil, mcpArgs...)
	if err != nil {
		return fmt.Errorf("create MCP client: %w", err)
	}
	defer c.Close()

	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{
		Name:    "reddy-collector",
		Version: "1.0.0",
	}
	if _, err := c.Initialize(ctx, initReq); err != nil {
		return fmt.Errorf("initialize MCP: %w", err)
	}

	var totalSaved int
	seen := make(map[string]bool) // deduplicate by URL within a run

	for _, query := range searchQueries {
		log.Printf("searching: %q", query)
		notes, err := searchNotes(ctx, c, query)
		if err != nil {
			log.Printf("search %q error: %v (skipping)", query, err)
			continue
		}
		log.Printf("  got %d results", len(notes))

		for _, note := range notes {
			if seen[note.SourceURL] {
				continue
			}
			seen[note.SourceURL] = true

			if !isRelevant(note) {
				continue
			}

			note.CollectedAt = time.Now()
			if _, err := st.Upsert(note); err != nil {
				log.Printf("  upsert %q: %v", note.Title, err)
				continue
			}
			log.Printf("  saved: %q", note.Title)
			totalSaved++
		}

		// Polite delay between searches to avoid rate limiting.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}

	log.Printf("collection done: %d activities saved/updated", totalSaved)
	return nil
}

func searchNotes(ctx context.Context, c *client.Client, query string) ([]*models.Activity, error) {
	req := mcp.CallToolRequest{}
	req.Params.Name = "search_notes"
	req.Params.Arguments = map[string]any{
		"keywords": query, // rednote-mcp uses "keywords", not "keyword"
	}

	result, err := c.CallTool(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("call search_notes: %w", err)
	}
	if result.IsError {
		// Include the tool's own error message for easier debugging.
		return nil, fmt.Errorf("tool error: %s", extractText(result))
	}

	// The server returns one TextContent item per note; parse each independently.
	var activities []*models.Activity
	for _, content := range result.Content {
		tc, ok := content.(mcp.TextContent)
		if !ok || tc.Text == "" {
			continue
		}
		if a := parseNoteBlock(tc.Text); a != nil {
			activities = append(activities, a)
		}
	}
	return activities, nil
}

// extractText pulls all text content from an MCP tool result into one string.
func extractText(result *mcp.CallToolResult) string {
	if result == nil {
		return ""
	}
	var parts []string
	for _, c := range result.Content {
		if tc, ok := c.(mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// parseNoteBlock parses one note block in the format the server emits:
//
//	标题: <title>
//	作者: <author>
//	内容: <content>
//	点赞: <n>
//	评论: <n>
//	链接: <url>
//	---
func parseNoteBlock(block string) *models.Activity {
	fields := map[string]string{}
	for _, line := range strings.Split(block, "\n") {
		if idx := strings.Index(line, ": "); idx != -1 {
			key := strings.TrimSpace(line[:idx])
			val := strings.TrimSpace(line[idx+2:])
			fields[key] = val
		}
	}

	title := fields["标题"]
	content := fields["内容"]
	url := fields["链接"]

	if title == "" && content == "" {
		return nil
	}
	return &models.Activity{
		Title:       title,
		Description: content,
		SourceURL:   url,
		Tags:        inferTags(title + " " + content),
	}
}

// isRelevant returns true if an activity is likely in the Bay Area and family-friendly.
func isRelevant(a *models.Activity) bool {
	if a.SourceURL == "" {
		return false
	}
	combined := strings.ToLower(a.Title + " " + a.Description)

	for _, kw := range bayAreaKeywords {
		if strings.Contains(combined, kw) {
			return true
		}
	}
	return false
}

// inferTags produces a small set of descriptive tags from free text.
func inferTags(text string) []string {
	lower := strings.ToLower(text)
	tagMap := map[string]string{
		"museum":     "museum",
		"park":       "park",
		"playground": "playground",
		"library":    "library",
		"class":      "class",
		"swim":       "swimming",
		"pool":       "swimming",
		"art":        "art",
		"music":      "music",
		"dance":      "dance",
		"story":      "storytime",
		"storytime":  "storytime",
		"hike":       "outdoors",
		"trail":      "outdoors",
		"nature":     "outdoors",
		"farm":       "farm",
		"zoo":        "animals",
		"animal":     "animals",
		"toddler":    "toddler",
		"baby":       "baby",
		"幼儿":         "toddler",
		"亲子":         "family",
		"博物馆":        "museum",
		"公园":         "park",
	}
	seen := map[string]bool{}
	var tags []string
	for kw, tag := range tagMap {
		if strings.Contains(lower, kw) && !seen[tag] {
			seen[tag] = true
			tags = append(tags, tag)
		}
	}
	return tags
}

// extractTitle takes the first sentence or first N chars as a title.
func extractTitle(text string) string {
	text = strings.TrimSpace(text)
	for i, r := range text {
		if unicode.In(r, unicode.Han) {
			continue
		}
		if r == '.' || r == '!' || r == '?' || r == '\n' {
			if i > 10 {
				return strings.TrimSpace(text[:i])
			}
		}
	}
	if len(text) > 80 {
		return text[:80] + "…"
	}
	return text
}
