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

var Version = "1.1.3"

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
	customConfigPath, cliArgs, err := parseGlobalFlags(os.Args[1:])
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	configFile, err := resolveConfigFile(customConfigPath)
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
	if len(cliArgs) < 1 {
		startREPL(configFile, &config)
		return
	}

	command := strings.ToLower(cliArgs[0])
	args := cliArgs[1:]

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
			stopDocs:   stopForegroundDocs,
			runHistory: runHistoryEntryInCLI(customConfigPath),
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

	_ = appendHistory(historyFilePath(), strings.Join(cliArgs, " "), historyLimit(&config))

	saveConfiguration(configFile, &config)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// stopForegroundDocs explains why "docs stop" does nothing from the command line: there the server
// runs in the foreground of its own process, so the user stops it there.
func stopForegroundDocs() error {
	return fmt.Errorf("no documentation server to stop: 'awsdo docs' serves in the foreground, so press Ctrl+C in that terminal (or use 'docs stop' in the REPL)")
}
