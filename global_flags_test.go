package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestParseGlobalFlags(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		wantConfig    string
		wantRemaining []string
		wantErr       string
	}{
		{"no flags", []string{"bastions", "ls"}, "", []string{"bastions", "ls"}, ""},
		{"separate value", []string{"--config", "test.json", "bastions", "ls"}, "test.json", []string{"bastions", "ls"}, ""},
		{"equals form", []string{"--config=test.json", "version"}, "test.json", []string{"version"}, ""},
		{"flag only starts the REPL", []string{"--config", "test.json"}, "test.json", []string{}, ""},
		{"flag after the command belongs to the command", []string{"bastions", "--config", "x"}, "", []string{"bastions", "--config", "x"}, ""},
		{"missing value", []string{"--config"}, "", nil, "--config requires a file path"},
		{"empty value", []string{"--config="}, "", nil, "--config requires a file path"},
		{"last one wins", []string{"--config", "a.json", "--config", "b.json", "version"}, "b.json", []string{"version"}, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			configPath, remaining, err := parseGlobalFlags(test.args)

			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("error = %v, want %q", err, test.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if configPath != test.wantConfig {
				t.Errorf("config path = %q, want %q", configPath, test.wantConfig)
			}

			if !equalStrings(remaining, test.wantRemaining) {
				t.Errorf("remaining = %v, want %v", remaining, test.wantRemaining)
			}
		})
	}
}

func TestResolveConfigFileCustomPathIsolatesHistory(t *testing.T) {
	t.Cleanup(func() { historyFileOverride = "" })

	customPath := filepath.Join(t.TempDir(), "test-config.json")

	configFile, err := resolveConfigFile(customPath)
	if err != nil {
		t.Fatal(err)
	}

	if configFile != customPath {
		t.Errorf("config file = %q, want %q", configFile, customPath)
	}

	if got := historyFilePath(); got != customPath+".history" {
		t.Errorf("history file = %q, want %q", got, customPath+".history")
	}
}
