package main

/*
	- - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
	awsdo
	Author: David Alexis

	This application wraps calls to the AWS CLI to simplify certain key tasks, like logging in,
	listing instances that match a given pattern, launching an SSM session, and starting a
	bastion host tunnel.
	- - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
*/

import (
	"fmt"
	"os"
	"strings"
)

var Version = "1.1.2"

// Commands that never change configuration, so they skip history recording and saving.
var readOnlyCommands = map[string]struct{}{
	"help":            {},
	"get-credentials": {},
	"credentials":     {},
	"history":         {},
	"shell-init":      {},
	"docs":            {},
	"repl":            {},
	"version":         {},
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func main() {
	configFile, err := configFilePath()
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	config, err := loadConfiguration(configFile)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	// Default to launching the REPL if no command is provided
	if len(os.Args) < 2 {
		startREPL(configFile, &config)
		return
	}

	command := strings.ToLower(os.Args[1])
	args := os.Args[2:]

	switch command {
	case "repl":
		startREPL(configFile, &config)
	case "shell-init":
		err = printShellInit(args)
	case "init":
		initCommand(&config)
	default:
		env := commandEnv{
			prefix:     "awsdo ",
			showDocs:   showDocs,
			runHistory: runHistoryEntryInCLI,
		}
		err = dispatchCommand(env, command, args, &config)
	}

	if err != nil {
		reportCommandResult(err)
		os.Exit(1)
	}

	if _, ok := readOnlyCommands[command]; ok {
		return
	}

	_ = appendHistory(historyFilePath(), strings.Join(os.Args[1:], " "), historyLimit(&config))

	saveConfiguration(configFile, &config)
}
