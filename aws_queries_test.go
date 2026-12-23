package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// installFakeAWS puts an "aws" script first on PATH for the duration of the test.
func installFakeAWS(t *testing.T, script string) {
	t.Helper()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "aws"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestQueryRDSDatabases(t *testing.T) {
	installFakeAWS(t, `echo '[{"ID":"orders-prod","Endpoint":"orders.example.com","Port":5432,"Engine":"postgres"},{"ID":"users-prod","Endpoint":"users.example.com","Port":3306,"Engine":"mysql"}]'`)

	tests := []struct {
		name   string
		filter string
		want   int
	}{
		{"no filter returns all", "", 2},
		{"filter matches case-insensitively", "ORDERS", 1},
		{"filter without matches", "billing", 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			databases, err := queryRDSDatabases("dev", test.filter)
			if err != nil {
				t.Fatal(err)
			}

			if len(databases) != test.want {
				t.Errorf("got %d databases, want %d", len(databases), test.want)
			}
		})
	}
}

func TestQueryEC2InstancesFlattensReservations(t *testing.T) {
	installFakeAWS(t, `echo '[[{"Instance":"i-1","Name":"bastion-a"},{"Instance":"i-2","Name":"bastion-b"}],[{"Instance":"i-3"}],[{"Instance":""}]]'`)

	instances, err := queryEC2Instances("dev", bastionNameFilter)
	if err != nil {
		t.Fatal(err)
	}

	if len(instances) != 3 {
		t.Fatalf("got %d instances, want 3", len(instances))
	}
}

func TestQueriesReportAWSFailures(t *testing.T) {
	installFakeAWS(t, `echo "Token has expired and refresh failed" >&2; exit 255`)

	_, rdsErr := queryRDSDatabases("dev", "")
	_, ec2Err := queryEC2Instances("dev", "bastion")

	for name, err := range map[string]error{"rds": rdsErr, "ec2": ec2Err} {
		if err == nil || !strings.Contains(err.Error(), "Token has expired") {
			t.Errorf("%s: error %v should carry the AWS CLI message", name, err)
		}
	}
}

func TestQueryEC2InstancesRejectsUnsafeFilter(t *testing.T) {
	installFakeAWS(t, `echo '[]'`)

	if _, err := queryEC2Instances("dev", "bad;filter"); err == nil {
		t.Error("expected an error for a filter with invalid characters")
	}
}

func TestIsLoggedIn(t *testing.T) {
	tests := []struct {
		name   string
		script string
		want   bool
	}{
		{"successful identity call", "exit 0", true},
		{"expired credentials", "exit 255", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			installFakeAWS(t, test.script)

			got, err := isLoggedIn("dev")
			if err != nil || got != test.want {
				t.Errorf("isLoggedIn = %v, %v; want %v, nil", got, err, test.want)
			}
		})
	}
}

func TestIsLoggedInReportsMissingCLI(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	if _, err := isLoggedIn("dev"); err == nil {
		t.Error("expected an error when the aws CLI cannot be started")
	}
}
