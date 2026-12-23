package main

import (
	"strings"
	"testing"
)

func TestDispatchCommandErrors(t *testing.T) {
	cliEnv := commandEnv{prefix: "awsdo ", showDocs: func() {}, runHistory: func(string, []string) {}}
	replEnv := commandEnv{showDocs: func() {}, runHistory: func(string, []string) {}}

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

func TestDispatchCommandSimpleCommands(t *testing.T) {
	var docsShown bool

	env := commandEnv{
		showDocs:   func() { docsShown = true },
		runHistory: func(string, []string) {},
	}

	if err := dispatchCommand(env, "docs", nil, &Configuration{}); err != nil || !docsShown {
		t.Errorf("docs: err=%v shown=%v", err, docsShown)
	}

	if err := dispatchCommand(env, "version", nil, &Configuration{}); err != nil {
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
