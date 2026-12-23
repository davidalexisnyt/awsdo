package main

import (
	"strings"
	"testing"
)

func TestTableColumnWidths(t *testing.T) {
	headers := []string{"Name", "Port"}
	first := [][]string{{"short", "5432"}}
	second := [][]string{{"a-much-longer-name", "1"}}

	got := tableColumnWidths(headers, first, second)
	want := []int{len("a-much-longer-name") + tablePadding, len("Port") + tablePadding}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("width[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestFitCell(t *testing.T) {
	tests := []struct {
		cell  string
		width int
		want  string
	}{
		{"ab", 5, "ab   "},
		{"abcde", 5, "abcde"},
		{"abcdefgh", 6, "abc..."},
	}

	for _, test := range tests {
		if got := fitCell(test.cell, test.width); got != test.want {
			t.Errorf("fitCell(%q, %d) = %q, want %q", test.cell, test.width, got, test.want)
		}
	}
}

func TestPrintTable(t *testing.T) {
	headers := []string{"Name", "Port"}
	rows := [][]string{{"db", "5432"}}

	output := captureStdout(t, func() {
		printTable(headers, rows, tableColumnWidths(headers, rows))
	})

	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if len(lines) != 5 {
		t.Fatalf("expected 5 lines, got %d:\n%s", len(lines), output)
	}

	wantStarts := []string{"┌", "│" + boldText, "├", "│db", "└"}
	for i, prefix := range wantStarts {
		if !strings.HasPrefix(lines[i], prefix) {
			t.Errorf("line %d = %q, want prefix %q", i, lines[i], prefix)
		}
	}
}

func TestEC2InstanceTableRowUsesPlaceholders(t *testing.T) {
	row := ec2InstanceTableRow(EC2Instance{Instance: "i-1"})
	want := []string{"(no name)", "i-1", "(no host)", "(unknown)", "(unknown)", "(none)"}

	for i, cell := range want {
		if row[i] != cell {
			t.Errorf("cell %d = %q, want %q", i, row[i], cell)
		}
	}
}

func TestConnectHost(t *testing.T) {
	if got := (EC2Instance{Instance: "i-1", Host: "10.0.0.5"}).ConnectHost(); got != "10.0.0.5" {
		t.Errorf("got %q, want the private IP", got)
	}

	if got := (EC2Instance{Instance: "i-1"}).ConnectHost(); got != "i-1" {
		t.Errorf("got %q, want the instance ID", got)
	}
}
