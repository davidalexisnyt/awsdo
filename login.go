package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func login(args []string, config *Configuration) error {
	fmt.Println()

	flagSet := flag.NewFlagSet("login", flag.ContinueOnError)
	profileFlag := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")

	if err := flagSet.Parse(args); err != nil {
		return fmt.Errorf("USAGE: awsdo login [--profile <aws cli profile>]")
	}

	commandArgs := []string{"sso", "login"}

	if len(*profileFlag) != 0 {
		commandArgs = append(commandArgs, "--profile", *profileFlag)
	} else if len(*profileShort) != 0 {
		commandArgs = append(commandArgs, "--profile", *profileShort)
	} else if len(config.DefaultProfile) != 0 {
		commandArgs = append(commandArgs, "--profile", config.DefaultProfile)
	}

	command := exec.Command("aws", commandArgs...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Stdin = os.Stdin
	err := command.Start()

	if err != nil {
		return err
	}

	if err := command.Wait(); err != nil {
		return err
	}

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// isLoggedIn reports whether the profile has working credentials. A non-zero exit from the AWS
// CLI means "not logged in"; an error means the CLI could not be run at all.
func isLoggedIn(profile string) (bool, error) {
	args := []string{"sts", "get-caller-identity", "--query", "Account"}

	if len(profile) != 0 {
		args = append(args, "--profile", profile)
	}

	command := exec.Command("aws", args...)

	if err := command.Start(); err != nil {
		return false, fmt.Errorf("failed to authenticate: %v", err)
	}

	return command.Wait() == nil, nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// ensureLoggedIn starts an SSO login when the profile has no working credentials.
func ensureLoggedIn(profile string, config *Configuration) error {
	loggedIn, err := isLoggedIn(profile)
	if err != nil {
		return err
	}

	if loggedIn {
		return nil
	}

	var loginArgs []string
	if profile != "" {
		loginArgs = []string{"--profile", profile}
	}

	return login(loginArgs, config)
}
