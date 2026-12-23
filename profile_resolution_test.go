package main

import (
	"strings"
	"testing"
)

func TestResolveProfileForName(t *testing.T) {
	config := &Configuration{Profiles: map[string]Profile{
		"dev":  {Bastions: map[string]Bastion{"db": {Instance: "i-1", Host: "h1"}}, Instances: map[string]Instance{"web": {ID: "i-2"}}},
		"prod": {Instances: map[string]Instance{"web": {ID: "i-3"}}},
	}}

	empty := ""

	tests := []struct {
		name    string
		kind    string
		target  string
		matches []profileMatch
		want    string
		wantErr string
	}{
		{"single bastion match", "bastion", "db", bastionProfileMatches(config, "db"), "dev", ""},
		{"single instance match", "instance", "web", instanceProfileMatches(config, "web")[:1], "dev", ""},
		{"no match", "bastion", "missing", bastionProfileMatches(config, "missing"), "", "no configured bastion named 'missing' in any profile"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveProfileForName(config, &empty, &empty, test.kind, test.target, test.matches)

			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("error = %v, want %q", err, test.wantErr)
				}

				return
			}

			if err != nil || got != test.want {
				t.Errorf("got %q, %v; want %q", got, err, test.want)
			}
		})
	}
}

func TestProfileMatchesAreSortedAndDescribed(t *testing.T) {
	config := &Configuration{Profiles: map[string]Profile{
		"prod": {Instances: map[string]Instance{"web": {ID: "i-3", Host: "10.0.0.3"}}},
		"dev":  {Instances: map[string]Instance{"web": {ID: "i-2", Host: "10.0.0.2"}}},
	}}

	matches := instanceProfileMatches(config, "web")
	if len(matches) != 2 || matches[0].Profile != "dev" || matches[1].Profile != "prod" {
		t.Fatalf("matches = %+v, want dev then prod", matches)
	}

	if matches[0].Detail != "id=i-2  host=10.0.0.2" {
		t.Errorf("detail = %q", matches[0].Detail)
	}
}

func TestResolveFilterWithoutPrompting(t *testing.T) {
	tests := []struct {
		name                       string
		flag, short, saved, wanted string
	}{
		{"long flag wins", "a", "b", "c", "a"},
		{"short flag next", "", "b", "c", "b"},
		{"saved value last", "", "", "c", "c"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveFilter(test.flag, test.short, test.saved, "unused prompt", false)
			if err != nil || got != test.wanted {
				t.Errorf("got %q, %v; want %q", got, err, test.wanted)
			}
		})
	}
}
