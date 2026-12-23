package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

const bastionNameFilter = "bastion"

const instanceQueryProjection = "Reservations[*].Instances[*].{Instance:InstanceId,AZ:Placement.AvailabilityZone,Name:Tags[?Key=='Name']|[0].Value,Host:PrivateIpAddress,State:State.Name,Type:InstanceType,PublicIP:PublicIpAddress,LaunchTime:LaunchTime}"

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// runAWSQuery runs the AWS CLI and returns its stdout. A failing command returns an error that
// carries the CLI's stderr, so callers never mistake an auth or network failure for an empty result.
func runAWSQuery(profile string, commandArgs ...string) ([]byte, error) {
	if profile != "" {
		commandArgs = append(commandArgs, "--profile", profile)
	}

	var stderr bytes.Buffer

	command := exec.Command("aws", commandArgs...)
	command.Stderr = &stderr

	output, err := command.Output()
	if err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}

		return nil, fmt.Errorf("aws %s failed: %s", commandArgs[0], message)
	}

	return output, nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// queryRDSDatabases lists RDS instances whose identifier contains filter (case-insensitive).
func queryRDSDatabases(profile string, filter string) ([]RDSDatabase, error) {
	output, err := runAWSQuery(profile,
		"rds",
		"describe-db-instances",
		"--query",
		"DBInstances[*].{ID:DBInstanceIdentifier,Endpoint:Endpoint.Address,Port:Endpoint.Port,Engine:Engine}",
		"--output=json",
	)
	if err != nil {
		return nil, err
	}

	if len(bytes.TrimSpace(output)) == 0 {
		return []RDSDatabase{}, nil
	}

	var databases []RDSDatabase
	if err := json.Unmarshal(output, &databases); err != nil {
		return nil, fmt.Errorf("failed to parse RDS database list: %v", err)
	}

	if filter == "" {
		return databases, nil
	}

	filterLower := strings.ToLower(filter)
	filtered := make([]RDSDatabase, 0, len(databases))

	for _, db := range databases {
		if strings.Contains(strings.ToLower(db.DBInstanceIdentifier), filterLower) {
			filtered = append(filtered, db)
		}
	}

	return filtered, nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// queryEC2Instances lists EC2 instances whose Name tag contains filter.
func queryEC2Instances(profile string, filter string) ([]EC2Instance, error) {
	if err := validateFilter(filter); err != nil {
		return nil, err
	}

	output, err := runAWSQuery(profile,
		"ec2",
		"describe-instances",
		"--query",
		instanceQueryProjection,
		"--filters",
		fmt.Sprintf("Name=tag:Name,Values=*%s*", filter),
		"--output=json",
	)
	if err != nil {
		return nil, err
	}

	if len(bytes.TrimSpace(output)) == 0 {
		return []EC2Instance{}, nil
	}

	var reservations [][]EC2Instance
	if err := json.Unmarshal(output, &reservations); err != nil {
		return nil, fmt.Errorf("failed to parse EC2 instance list: %v", err)
	}

	var instances []EC2Instance

	for _, reservation := range reservations {
		for _, instance := range reservation {
			if instance.Instance != "" {
				instances = append(instances, instance)
			}
		}
	}

	return instances, nil
}
