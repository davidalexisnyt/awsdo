package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// parseGlobalFlags strips the options that precede the command, currently only
// "--config <path>" and "--config=<path>", and returns the remaining arguments.
func parseGlobalFlags(args []string) (configPath string, remaining []string, err error) {
	for len(args) > 0 {
		switch {
		case args[0] == "--config":
			if len(args) < 2 {
				return "", nil, errors.New("--config requires a file path")
			}

			configPath, args = args[1], args[2:]
		case strings.HasPrefix(args[0], "--config="):
			configPath, args = strings.TrimPrefix(args[0], "--config="), args[1:]
		default:
			return configPath, args, nil
		}

		if strings.TrimSpace(configPath) == "" {
			return "", nil, errors.New("--config requires a file path")
		}
	}

	return configPath, args, nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// resolveConfigFile returns the config file to use. An explicit path is used as given, without the
// legacy-file migration, and gets its own history file so a test run never touches the real one.
func resolveConfigFile(configPath string) (string, error) {
	if configPath == "" {
		return configFilePath()
	}

	absolute, err := filepath.Abs(configPath)
	if err != nil {
		return "", fmt.Errorf("could not resolve config file path %q: %v", configPath, err)
	}

	historyFileOverride = absolute + ".history"

	return absolute, nil
}
