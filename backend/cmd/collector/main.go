// collector is a CLI tool that fetches family-friendly activities from RedNote
// and stores them in the local SQLite database.
//
// Usage:
//
//	collector -db ./activities.db [-mcp rednote-mcp]
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/lain/reddy/backend/internal/collector"
	"github.com/lain/reddy/backend/internal/store"
)

func main() {
	dbPath := flag.String("db", "./activities.db", "path to SQLite database file")
	mcpCmd := flag.String("mcp", "rednote-mcp", "MCP server command")
	mcpArgsStr := flag.String("mcp-args", "--stdio", "space-separated MCP server arguments")
	flag.Parse()

	mcpArgs := strings.Fields(*mcpArgsStr)

	st, err := store.New(*dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := collector.Run(ctx, st, *mcpCmd, mcpArgs); err != nil {
		log.Fatalf("collector: %v", err)
	}
}
