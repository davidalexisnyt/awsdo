package main

import (
	"strings"
	"testing"
)

func TestDispatchCommandErrors(t *testing.T) {
	cliEnv := commandEnv{prefix: "awsdo ", showDocs: func() error { return nil }, stopDocs: func() error { return nil }, runHistory: func(string, []string) {}}
	replEnv := commandEnv{showDocs: func() error { return nil }, stopDocs: func() error { return nil }, runHistory: func(string, []string) {}}

	tests := []struct {
		name    string
		env     commandEnv
		command string
		args    []string
		want    []string
	}{
		{"unknown command in CLI", cliEnv, "bogus", nil, []string{"Invalid command: bogus", "'awsdo help'"}},
		{"unknown command in REPL", replEnv, "bogus", nil, []string{"Invalid command: bogus", "'help'"}},
		{"unknown resource subcommand", cliEnv, "instances", []string{"bogus"}, []string{"Invalid instances subcommand: bogus", "find, list, add, update, remove, rename", "'awsdo help instances'"}},
		{"profiles lacks update", replEnv, "profiles", []string{"update"}, []string{"Invalid profiles subcommand: update", "list, add, remove"}},
		{"verb without object", cliEnv, "add", nil, []string{"Usage: awsdo add <instance|bastion|profile>"}},
		{"alias verb without object", replEnv, "rm", nil, []string{"Usage: rm <instance|bastion|profile>"}},
		{"update has no profile target", replEnv, "update", []string{"profile"}, []string{"Invalid object: profile", "'update instance'", "'update bastion'"}},
		{"find only supports instances", cliEnv, "find", []string{"bastion"}, []string{"Invalid object: bastion", "'awsdo find instance'"}},
		{"set is not a top-level verb", replEnv, "set", []string{"bastion"}, []string{"Invalid command: set"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := dispatchCommand(test.env, test.command, test.args, &Configuration{})
			if err == nil {
				t.Fatalf("expected an error, got nil")
			}

			for _, fragment := range test.want {
				if !strings.Contains(err.Error(), fragment) {
					t.Errorf("error %q does not contain %q", err.Error(), fragment)
				}
			}
		})
	}
}

func TestDispatchDocsCommand(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantCalls string
		wantErr   string
	}{
		{"no argument serves the docs", nil, "show", ""},
		{"stop stops the server", []string{"stop"}, "stop", ""},
		{"stop is case-insensitive", []string{"STOP"}, "stop", ""},
		{"unknown argument", []string{"restart"}, "", "Usage: awsdo docs [stop]"},
		{"extra arguments", []string{"stop", "now"}, "", "Usage: awsdo docs [stop]"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var calls string

			env := commandEnv{
				prefix:     "awsdo ",
				showDocs:   func() error { calls += "show"; return nil },
				stopDocs:   func() error { calls += "stop"; return nil },
				runHistory: func(string, []string) {},
			}

			err := dispatchCommand(env, "docs", test.args, &Configuration{})

			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("error = %v, want %q", err, test.wantErr)
				}
			} else if err != nil {
				t.Fatal(err)
			}

			if calls != test.wantCalls {
				t.Errorf("calls = %q, want %q", calls, test.wantCalls)
			}
		})
	}
}

func TestDispatchVersion(t *testing.T) {
	if err := dispatchCommand(commandEnv{}, "version", nil, &Configuration{}); err != nil {
		t.Errorf("version: %v", err)
	}
}

func TestHasConnectionFlag(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{nil, false},
		{[]string{"my-bastion"}, false},
		{[]string{"--filter", "x"}, false},
		{[]string{"--host", "db"}, true},
		{[]string{"--port=5432"}, true},
		{[]string{"name", "--local-port", "7001"}, true},
		{[]string{"--portal"}, false},
	}

	for _, test := range tests {
		if got := hasConnectionFlag(test.args); got != test.want {
			t.Errorf("hasConnectionFlag(%v) = %v, want %v", test.args, got, test.want)
		}
	}
}

func TestCanonicalVerb(t *testing.T) {
	tests := map[string]string{"ls": "list", "rm": "remove", "mv": "rename", "up": "update", "add": "add"}

	for word, want := range tests {
		if got := canonicalVerb(word); got != want {
			t.Errorf("canonicalVerb(%q) = %q, want %q", word, got, want)
		}
	}
}
