package main

import (
	"fmt"
	"strings"
)

// commandEnv carries the behavior that differs between one-shot CLI runs and the REPL.
type commandEnv struct {
	// prefix is prepended to command names in messages: "awsdo " for the CLI, "" for the REPL.
	prefix     string
	showDocs   func() error
	stopDocs   func() error
	runHistory func(command string, args []string)
}

type commandHandler func(args []string, config *Configuration) error

type verbHandler struct {
	verb string
	run  commandHandler
}

type resourceCommands struct {
	plural   string
	singular string
	verbs    []verbHandler
}

func (r resourceCommands) handler(verb string) commandHandler {
	for _, candidate := range r.verbs {
		if candidate.verb == verb {
			return candidate.run
		}
	}

	return nil
}

var resourceTable = []resourceCommands{
	{plural: "instances", singular: "instance", verbs: []verbHandler{
		{"find", findInstances},
		{"list", listInstances},
		{"add", addInstance},
		{"update", updateInstance},
		{"remove", removeInstance},
		{"rename", renameInstance},
	}},
	{plural: "bastions", singular: "bastion", verbs: []verbHandler{
		{"list", listBastions},
		{"add", addBastion},
		{"update", updateOrSetBastion},
		{"set", setBastion},
		{"remove", removeBastion},
		{"rename", renameBastion},
	}},
	{plural: "profiles", singular: "profile", verbs: []verbHandler{
		{"list", listProfiles},
		{"add", addProfile},
		{"remove", removeProfile},
	}},
}

var verbAliases = map[string]string{
	"ls": "list",
	"rm": "remove",
	"mv": "rename",
	"up": "update",
}

// Verbs accepted before the resource, as in "add bastion". "set" is only valid after it.
var verbFirstCommands = map[string]bool{
	"list":   true,
	"add":    true,
	"update": true,
	"remove": true,
	"rename": true,
	"find":   true,
}

func canonicalVerb(word string) string {
	if verb, ok := verbAliases[word]; ok {
		return verb
	}

	return word
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// dispatchCommand routes a command shared by the CLI and the REPL to its handler. It never exits
// or prints errors itself; callers decide how to report the result.
func dispatchCommand(env commandEnv, command string, args []string, config *Configuration) error {
	switch command {
	case "help":
		topic := ""
		if len(args) > 0 {
			topic = strings.ToLower(args[0])
		}

		showHelp(topic)
		return nil
	case "login":
		return login(args, config)
	case "get-credentials", "credentials":
		return getCredentials(args, config)
	case "terminal":
		return startSSMSession(args, config)
	case "bastion":
		return startBastionTunnel(args, config)
	case "history":
		return historyCommand(args, config, env.runHistory)
	case "docs":
		return runDocsCommand(env, args)
	case "version":
		fmt.Println("awsdo version", Version)
		return nil
	}

	for _, resource := range resourceTable {
		if command == resource.plural {
			return runResourceSubcommand(env, resource, args, config)
		}
	}

	if verb := canonicalVerb(command); verbFirstCommands[verb] {
		return runVerbOnResource(env, verb, command, args, config)
	}

	return fmt.Errorf("Invalid command: %s\nUse '%shelp' to see available commands.", command, env.prefix)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// runResourceSubcommand handles the "<resource> <verb>" form, e.g. "bastions add". Without a verb
// it lists.
func runResourceSubcommand(env commandEnv, resource resourceCommands, args []string, config *Configuration) error {
	if len(args) == 0 {
		return resource.handler("list")(args, config)
	}

	subcommand := strings.ToLower(args[0])

	run := resource.handler(canonicalVerb(subcommand))
	if run == nil {
		verbs := make([]string, 0, len(resource.verbs))
		for _, candidate := range resource.verbs {
			verbs = append(verbs, candidate.verb)
		}

		return fmt.Errorf("Invalid %s subcommand: %s\nValid subcommands: %s. Use '%shelp %s' for more information.",
			resource.plural, subcommand, strings.Join(verbs, ", "), env.prefix, resource.plural)
	}

	return run(args[1:], config)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// runVerbOnResource handles the "<verb> <resource>" form, e.g. "add bastion".
func runVerbOnResource(env commandEnv, verb, typedCommand string, args []string, config *Configuration) error {
	var supported []resourceCommands
	for _, resource := range resourceTable {
		if resource.handler(verb) != nil {
			supported = append(supported, resource)
		}
	}

	singulars := make([]string, 0, len(supported))
	examples := make([]string, 0, len(supported))
	for _, resource := range supported {
		singulars = append(singulars, resource.singular)
		examples = append(examples, fmt.Sprintf("'%s%s %s'", env.prefix, typedCommand, resource.singular))
	}

	if len(args) == 0 {
		return fmt.Errorf("Usage: %s%s <%s> [options]", env.prefix, typedCommand, strings.Join(singulars, "|"))
	}

	object := strings.ToLower(args[0])

	for _, resource := range supported {
		if object == resource.singular || object == resource.plural {
			return resource.handler(verb)(args[1:], config)
		}
	}

	return fmt.Errorf("Invalid object: %s\nUse %s", object, strings.Join(examples, ", "))
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// updateOrSetBastion sends connection-detail flags to "bastions set" and everything else to the
// interactive "bastions update".
func updateOrSetBastion(args []string, config *Configuration) error {
	if hasConnectionFlag(args) {
		return setBastion(args, config)
	}

	return updateBastion(args, config)
}

func hasConnectionFlag(args []string) bool {
	for _, arg := range args {
		for _, flagName := range []string{"--host", "--port", "--local-port"} {
			if arg == flagName || strings.HasPrefix(arg, flagName+"=") {
				return true
			}
		}
	}

	return false
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func runDocsCommand(env commandEnv, args []string) error {
	switch {
	case len(args) == 0:
		return env.showDocs()
	case len(args) == 1 && strings.ToLower(args[0]) == "stop":
		return env.stopDocs()
	}

	return fmt.Errorf("Usage: %sdocs [stop]", env.prefix)
}
