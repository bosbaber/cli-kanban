package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/bosbaber/cli-kanban/internal/db"
	"github.com/bosbaber/cli-kanban/internal/store"
)

func TestDumpTable_EmptyTable(t *testing.T) {
	database, err := db.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	var buf bytes.Buffer
	if err := dumpTable(database, "issues", &buf); err != nil {
		t.Fatalf("dumpTable() error: %v", err)
	}

	if buf.Len() != 0 {
		t.Errorf("expected empty output for empty table, got %q", buf.String())
	}
}

func TestDumpTable_WithData(t *testing.T) {
	database, err := db.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	s := store.New(database)
	_, err = s.CreateIssue("Test issue", "Description here", "high", "backlog", "")
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := dumpTable(database, "issues", &buf); err != nil {
		t.Fatalf("dumpTable() error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "INSERT INTO issues") {
		t.Errorf("output should contain INSERT statement, got %q", output)
	}
	if !strings.Contains(output, "Test issue") {
		t.Errorf("output should contain issue data, got %q", output)
	}
}
