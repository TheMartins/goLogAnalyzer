package main

import "testing"

func TestParseFinalDuration(t *testing.T) {
	// use escaped unicode for 'ç' and 'ã' to avoid encoding issues in the source file
	line := "2025-10-28 11:13:31,398 INFO  - Equipamento 510: Consulta de acesso - 0000001871974005 [Dura\u00E7\u00E3o: 97ms]"
	d, ok := parseFinalDuration(line)
	if !ok {
		t.Fatalf("expected to parse duration from line: %s", line)
	}
	if d != 97 {
		t.Fatalf("expected duration 97, got %d", d)
	}
}
