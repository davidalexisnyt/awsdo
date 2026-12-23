package main

import "strings"

// partitionFlagArgs splits args into flag tokens and positionals so flags may appear after a
// positional name, which Go's flag package does not allow. It assumes every flag takes a value:
// "--flag value" consumes the following token unless that token starts with "-", and "--flag=value"
// is a single token.
func partitionFlagArgs(args []string) (flagTokens []string, positionals []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]

		if !strings.HasPrefix(arg, "-") {
			positionals = append(positionals, arg)
			continue
		}

		flagTokens = append(flagTokens, arg)

		hasInlineValue := strings.Contains(arg, "=")
		hasNextValue := i+1 < len(args) && !strings.HasPrefix(args[i+1], "-")

		if !hasInlineValue && hasNextValue {
			i++
			flagTokens = append(flagTokens, args[i])
		}
	}

	return flagTokens, positionals
}
