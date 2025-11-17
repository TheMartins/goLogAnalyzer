package parser

import (
	"io/ioutil"
	"os"
	"testing"
	"time"
)

func TestParseFile_basic(t *testing.T) {
	content := "2025-10-28T15:04:05Z INFO started\n2025-10-28T15:05:00Z ERROR something bad\n"
	tmp, err := ioutil.TempFile("", "golog_test_*.log")
	if err != nil {
		t.Fatalf("tempfile: %v", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(content); err != nil {
		t.Fatalf("write: %v", err)
	}
	tmp.Close()

	entries, err := ParseFile(tmp.Name())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].Level != "INFO" || entries[1].Level != "ERROR" {
		t.Fatalf("unexpected levels: %v", entries)
	}
	// check timestamp parsing
	expected := time.Date(2025, 10, 28, 15, 4, 5, 0, time.UTC)
	if !entries[0].Timestamp.Equal(expected) {
		t.Fatalf("unexpected timestamp: %v", entries[0].Timestamp)
	}
}
