package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sort"
	"strconv"
	"strings"
)

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func listBastions(args []string, config *Configuration) error {
	flagSet := flag.NewFlagSet("bastions list", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo bastions list [--profile <aws cli profile>]")
	}

	if err := flagSet.Parse(args); err != nil {
		return nil
	}

	// List all bastions across all profiles
	if config.Profiles == nil {
		fmt.Println("\nNo bastions configured.")
		fmt.Println()
		return nil
	}

	// Collect all bastions grouped by profile
	type bastionRow struct {
		Bastion     Bastion
		BastionName string
		IsDefault   bool
	}

	// Map to group bastions by profile
	profileGroups := make(map[string][]bastionRow)

	for profileName, profileInfo := range config.Profiles {
		// If profile filter is specified, only show that profile
		if *profile != "" || *profileShort != "" {
			targetProfile := *profile

			if *profileShort != "" {
				targetProfile = *profileShort
			}

			if profileName != targetProfile {
				continue
			}
		}

		if len(profileInfo.Bastions) > 0 {
			var bastions []bastionRow
			for name, bastion := range profileInfo.Bastions {
				bastions = append(bastions, bastionRow{
					Bastion:     bastion,
					BastionName: name,
					IsDefault:   profileInfo.DefaultBastion == name,
				})
			}
			// Sort bastions by name within this profile
			sort.Slice(bastions, func(i, j int) bool {
				return bastions[i].BastionName < bastions[j].BastionName
			})
			profileGroups[profileName] = bastions
		}
	}

	if len(profileGroups) == 0 {
		fmt.Println("\nNo bastions configured.")
		fmt.Println()
		return nil
	}

	// Get sorted list of profile names
	var profileNames []string
	for profileName := range profileGroups {
		profileNames = append(profileNames, profileName)
	}
	sort.Strings(profileNames)

	// Calculate maximum column widths from all bastions
	maxNameWidth := len("Name") // Start with header width
	maxHostWidth := len("Host")
	maxInstanceWidth := len("Instance")
	maxPortWidth := len("Port")
	maxLocalPortWidth := len("LPort")

	// Iterate through all bastions to find maximum widths
	for _, bastions := range profileGroups {
		for _, row := range bastions {
			// Calculate name width (including "*" for default)
			name := row.BastionName
			if row.IsDefault {
				name = "*" + name
			}
			if len(name) > maxNameWidth {
				maxNameWidth = len(name)
			}

			// Calculate other column widths
			if len(row.Bastion.Host) > maxHostWidth {
				maxHostWidth = len(row.Bastion.Host)
			}
			if len(row.Bastion.Instance) > maxInstanceWidth {
				maxInstanceWidth = len(row.Bastion.Instance)
			}

			// Port and Local Port as strings
			portStr := strconv.Itoa(row.Bastion.Port)
			if len(portStr) > maxPortWidth {
				maxPortWidth = len(portStr)
			}

			localPortStr := strconv.Itoa(row.Bastion.LocalPort)
			if len(localPortStr) > maxLocalPortWidth {
				maxLocalPortWidth = len(localPortStr)
			}
		}
	}

	// Add 2 characters padding for readability
	const padding = 2
	colNameWidth := maxNameWidth + padding
	colHostWidth := maxHostWidth + padding
	colInstanceWidth := maxInstanceWidth + padding
	colPortWidth := maxPortWidth + padding
	colLocalPortWidth := maxLocalPortWidth + padding

	// Helper function to truncate string to width
	truncate := func(s string, width int) string {
		if len(s) > width {
			return s[:width-3] + "..."
		}
		return s + strings.Repeat(" ", width-len(s))
	}

	// Helper function to format integer to string with padding
	formatInt := func(n int, width int) string {
		s := strconv.Itoa(n)
		if len(s) > width {
			return s[:width-3] + "..."
		}
		return s + strings.Repeat(" ", width-len(s))
	}

	// ANSI escape codes for bold
	bold := "\033[1m"
	reset := "\033[0m"

	fmt.Println()

	// Display each profile group
	for i, profileName := range profileNames {
		bastions := profileGroups[profileName]

		// Print profile header
		if i > 0 {
			fmt.Println()
		}
		fmt.Printf("%sProfile: %s%s\n", bold, profileName, reset)

		// Print top border
		fmt.Printf("┌%s┬%s┬%s┬%s┬%s┐\n",
			strings.Repeat("─", colNameWidth),
			strings.Repeat("─", colHostWidth),
			strings.Repeat("─", colInstanceWidth),
			strings.Repeat("─", colPortWidth),
			strings.Repeat("─", colLocalPortWidth))

		// Print header row
		fmt.Printf("│%s%s%s│%s%s%s│%s%s%s│%s%s%s│%s%s%s│\n",
			bold, truncate("Name", colNameWidth), reset,
			bold, truncate("Host", colHostWidth), reset,
			bold, truncate("Instance", colInstanceWidth), reset,
			bold, truncate("Port", colPortWidth), reset,
			bold, truncate("LPort", colLocalPortWidth), reset)

		// Print separator between header and data
		fmt.Printf("├%s┼%s┼%s┼%s┼%s┤\n",
			strings.Repeat("─", colNameWidth),
			strings.Repeat("─", colHostWidth),
			strings.Repeat("─", colInstanceWidth),
			strings.Repeat("─", colPortWidth),
			strings.Repeat("─", colLocalPortWidth))

		// Print data rows
		for _, row := range bastions {
			name := row.BastionName
			if row.IsDefault {
				name = "*" + name
			}

			fmt.Printf("│%s│%s│%s│%s│%s│\n",
				truncate(name, colNameWidth),
				truncate(row.Bastion.Host, colHostWidth),
				truncate(row.Bastion.Instance, colInstanceWidth),
				formatInt(row.Bastion.Port, colPortWidth),
				formatInt(row.Bastion.LocalPort, colLocalPortWidth))
		}

		// Print bottom border
		fmt.Printf("└%s┴%s┴%s┴%s┴%s┘\n",
			strings.Repeat("─", colNameWidth),
			strings.Repeat("─", colHostWidth),
			strings.Repeat("─", colInstanceWidth),
			strings.Repeat("─", colPortWidth),
			strings.Repeat("─", colLocalPortWidth))
	}

	fmt.Println()

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
type bastionByNameMatch struct {
	ProfileKey  string
	BastionName string
	Bastion     Bastion
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func findBastionsByNameAcrossProfiles(config *Configuration, name string) []bastionByNameMatch {
	var out []bastionByNameMatch
	if config.Profiles == nil {
		return out
	}

	for pk, prof := range config.Profiles {
		if prof.Bastions == nil {
			continue
		}

		if b, ok := prof.Bastions[name]; ok {
			out = append(out, bastionByNameMatch{
				ProfileKey:  pk,
				BastionName: name,
				Bastion:     b,
			})
		}
	}

	return out
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func promptChooseAmongBastionMatches(matches []bastionByNameMatch) (bastionByNameMatch, error) {
	if len(matches) == 0 {
		return bastionByNameMatch{}, fmt.Errorf("no matches")
	}

	if len(matches) == 1 {
		return matches[0], nil
	}

	fmt.Println("Multiple configured bastions match this name:")
	for i, m := range matches {
		fmt.Printf("  %d. profile=%s  instance=%s  host=%s\n", i+1, m.ProfileKey, m.Bastion.Instance, m.Bastion.Host)
	}

	line, err := askForLine("Select number: ")
	if err != nil {
		return bastionByNameMatch{}, err
	}

	idx, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || idx < 1 || idx > len(matches) {
		return bastionByNameMatch{}, fmt.Errorf("invalid selection")
	}

	return matches[idx-1], nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// fetchRDSDatabases queries RDS databases matching filter and prints the numbered result list.
// An empty result is not an error; callers decide how to proceed.
func fetchRDSDatabases(profile, filter string) ([]RDSDatabase, error) {
	fmt.Println("\nQuerying RDS databases...")

	databases, err := queryRDSDatabases(profile, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to query RDS databases: %v", err)
	}

	if len(databases) == 0 {
		fmt.Println("No RDS databases found.")
		return databases, nil
	}

	fmt.Println("\nAvailable RDS databases:")
	for i, db := range databases {
		fmt.Printf("  %d. %s (%s) - %s:%d\n", i+1, db.DBInstanceIdentifier, db.Engine, db.Endpoint, db.Port)
	}

	return databases, nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// fetchBastionInstances queries EC2 bastion instances matching filter and fails when none exist.
func fetchBastionInstances(profile, filter string) ([]EC2Instance, error) {
	fmt.Println("\nQuerying bastion instances...")

	instances, err := queryBastionInstances(profile, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to query bastion instances: %v", err)
	}

	if len(instances) == 0 {
		return nil, fmt.Errorf("no bastion instances found")
	}

	return instances, nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func addBastion(args []string, config *Configuration) error {
	flagSet := flag.NewFlagSet("bastions add", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")
	filterFlag := flagSet.String("filter", "", "--filter <filter text>")
	filterShort := flagSet.String("f", "", "--filter <filter text>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo bastions add [--profile <aws cli profile>] [--filter <filter text>]")
	}

	if err := flagSet.Parse(args); err != nil {
		return nil
	}

	currentProfile, err := ensureProfile(config, profile, profileShort)
	if err != nil {
		return err
	}

	// Ensure that we're logged in before running the command
	if !isLoggedIn(currentProfile) {
		loginArgs := []string{"--profile", currentProfile}

		if err := login(loginArgs, config); err != nil {
			return err
		}
	}

	profileInfo := config.Profiles[currentProfile]

	if profileInfo.Bastions == nil {
		profileInfo.Bastions = make(map[string]Bastion)
	}

	var filter string
	if *filterFlag != "" {
		filter = *filterFlag
	} else if *filterShort != "" {
		filter = *filterShort
	} else {
		filterInput, err := askForLine("Enter filter text for bastion EC2 Name tag (substring match): ")
		if err != nil {
			return err
		}
		filter = strings.TrimSpace(filterInput)
		if filter == "" {
			return fmt.Errorf("filter text cannot be empty")
		}
	}

	databases, err := fetchRDSDatabases(currentProfile, filter)
	if err != nil {
		return err
	}

	var selectedDB *RDSDatabase

	if len(databases) > 0 {
		dbSelection, err := askForLine("\nSelect database number (or 0 to skip): ")
		if err != nil {
			return err
		}
		dbIndex, err := strconv.Atoi(strings.TrimSpace(dbSelection))

		if err != nil || dbIndex < 0 || dbIndex > len(databases) {
			return fmt.Errorf("invalid selection")
		}

		if dbIndex > 0 {
			selectedDB = &databases[dbIndex-1]
		}
	}

	bastionInstances, err := fetchBastionInstances(currentProfile, "")
	if err != nil {
		return err
	}

	// Display bastion instances and let user select
	fmt.Println("\nAvailable bastion instances:")

	for i, inst := range bastionInstances {
		fmt.Printf("  %d. %s (%s)\n", i+1, inst.Name, inst.Instance)
	}

	instSelection, err := askForLine("\nSelect bastion instance number: ")
	if err != nil {
		return err
	}
	instIndex, err := strconv.Atoi(strings.TrimSpace(instSelection))

	if err != nil || instIndex < 1 || instIndex > len(bastionInstances) {
		return fmt.Errorf("invalid selection")
	}

	selectedBastionInstance := bastionInstances[instIndex-1]

	// Get bastion name
	bastionName, err := askForLine("\nEnter bastion name: ")
	if err != nil {
		return err
	}
	bastionName = strings.TrimSpace(bastionName)

	if bastionName == "" {
		// Generate a default name from database identifier
		if selectedDB != nil {
			bastionName = selectedDB.DBInstanceIdentifier
		} else {
			bastionName = fmt.Sprintf("bastion-%d", len(profileInfo.Bastions)+1)
		}
	}

	// Generate unique ID for the bastion
	bastionID, err := generateBastionID()
	if err != nil {
		return fmt.Errorf("failed to generate bastion ID: %v", err)
	}

	// Create bastion configuration
	newBastion := Bastion{
		ID:       bastionID,
		Name:     bastionName,
		Profile:  currentProfile,
		Instance: selectedBastionInstance.Instance,
		Filter:   filter,
	}

	if selectedDB != nil {
		newBastion.Host = selectedDB.Endpoint
		newBastion.Port = selectedDB.Port
	} else {
		// Prompt for host and port
		host, err := askForLine("Enter remote host: ")
		if err != nil {
			return err
		}
		newBastion.Host = strings.TrimSpace(host)

		portStr, err := askForLine("Enter remote port: ")
		if err != nil {
			return err
		}

		port, err := strconv.Atoi(strings.TrimSpace(portStr))
		if err != nil {
			return fmt.Errorf("invalid port: %v", err)
		}

		newBastion.Port = port
	}

	// Find available local port
	localPort, err := findAvailableLocalPort(7000)
	if err != nil {
		return fmt.Errorf("failed to find available local port: %v", err)
	}

	fmt.Printf("Using local port: %d\n", localPort)
	localPortStr, err := askForLine("Enter local port (or press Enter to use suggested): ")
	if err != nil {
		return err
	}
	localPortStr = strings.TrimSpace(localPortStr)

	if localPortStr != "" {
		customPort, err := strconv.Atoi(localPortStr)
		if err == nil {
			localPort = customPort
		}
	}

	newBastion.LocalPort = localPort

	// Save to configuration
	profileInfo.Bastions[bastionName] = newBastion

	if profileInfo.DefaultBastion == "" {
		profileInfo.DefaultBastion = bastionName
	}

	profileInfo.Name = currentProfile
	config.Profiles[currentProfile] = profileInfo

	// Update ID lookup map
	if config.BastionLookup == nil {
		config.BastionLookup = make(map[string]BastionLookup)
	}

	config.BastionLookup[bastionID] = BastionLookup{
		Profile: currentProfile,
		Name:    bastionName,
	}

	fmt.Printf("\nBastion '%s' (ID: %s) configured successfully!\n", bastionName, bastionID)

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func updateBastion(args []string, config *Configuration) error {
	flagTokens, positionals := partitionUpdateSubcommandArgs(args)

	flagSet := flag.NewFlagSet("bastions update", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")
	filterFlag := flagSet.String("filter", "", "--filter <filter text>")
	filterShort := flagSet.String("f", "", "--filter <filter text>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo bastions update [--profile <aws cli profile>] [--filter <filter text>] [<bastion name>]")
	}

	if err := flagSet.Parse(flagTokens); err != nil {
		return err
	}

	var targetBastionName string
	switch {
	case len(positionals) > 1:
		return fmt.Errorf("too many arguments: expected at most one bastion name")
	case len(positionals) == 1:
		targetBastionName = positionals[0]
	default:
		nameInput, err := askForLine("Enter bastion name to update: ")
		if err != nil {
			return err
		}
		targetBastionName = strings.TrimSpace(nameInput)
		if targetBastionName == "" {
			return fmt.Errorf("bastion name is required")
		}
	}

	profileExplicit := *profile != "" || *profileShort != ""

	var currentProfile string
	var err error

	if profileExplicit {
		currentProfile, err = ensureProfile(config, profile, profileShort)
		if err != nil {
			return err
		}
	} else {
		matches := findBastionsByNameAcrossProfiles(config, targetBastionName)
		switch len(matches) {
		case 0:
			return fmt.Errorf("no configured bastion named '%s' in any profile", targetBastionName)
		case 1:
			currentProfile = matches[0].ProfileKey
		default:
			chosen, err := promptChooseAmongBastionMatches(matches)
			if err != nil {
				return err
			}

			currentProfile = chosen.ProfileKey
		}
	}

	if config.Profiles == nil {
		config.Profiles = make(map[string]Profile)
	}

	if _, ok := config.Profiles[currentProfile]; !ok {
		config.Profiles[currentProfile] = Profile{
			Name:      currentProfile,
			Bastions:  make(map[string]Bastion),
			Instances: make(map[string]Instance),
		}
	}

	if !isLoggedIn(currentProfile) {
		loginArgs := []string{"--profile", currentProfile}
		if err := login(loginArgs, config); err != nil {
			return err
		}
	}

	profileInfo := config.Profiles[currentProfile]
	if profileInfo.Bastions == nil {
		profileInfo.Bastions = make(map[string]Bastion)
	}

	existingBastion, exists := profileInfo.Bastions[targetBastionName]
	if !exists {
		return fmt.Errorf("bastion '%s' not found in profile '%s'", targetBastionName, currentProfile)
	}

	existingBastionID := existingBastion.ID

	if existingBastionID == "" {
		newID, err := generateBastionID()
		if err != nil {
			return fmt.Errorf("failed to generate bastion ID: %v", err)
		}

		existingBastionID = newID
	}

	var filter string
	if *filterFlag != "" {
		filter = *filterFlag
	} else if *filterShort != "" {
		filter = *filterShort
	} else if existingBastion.Filter != "" {
		filter = existingBastion.Filter
	} else {
		filterInput, err := askForLine("Enter bastion EC2 Name-tag filter substring [bastion]: ")
		if err != nil {
			return err
		}

		filter = strings.TrimSpace(filterInput)
	}

	databases, err := fetchRDSDatabases(currentProfile, filter)
	if err != nil {
		return err
	}

	var selectedDB *RDSDatabase
	if len(databases) == 1 {
		selectedDB = &databases[0]
		fmt.Printf("\nAutomatically selected database '%s' (%s) since it's the only result.\n", selectedDB.DBInstanceIdentifier, selectedDB.Engine)
	} else if len(databases) > 1 {
		dbSelection, err := askForLine("\nSelect database number (or 0 to skip): ")
		if err != nil {
			return err
		}

		dbIndex, err := strconv.Atoi(strings.TrimSpace(dbSelection))
		if err != nil || dbIndex < 0 || dbIndex > len(databases) {
			return fmt.Errorf("invalid selection")
		}

		if dbIndex > 0 {
			selectedDB = &databases[dbIndex-1]
		}
	}

	filter = "bastion"
	bastionInstances, err := fetchBastionInstances(currentProfile, filter)
	if err != nil {
		return err
	}

	var selectedBastionInstance EC2Instance
	if len(bastionInstances) == 1 {
		selectedBastionInstance = bastionInstances[0]
		fmt.Printf("\nAutomatically selected bastion instance '%s' (ID: %s) since it's the only result.\n", selectedBastionInstance.Name, selectedBastionInstance.Instance)
	} else {
		fmt.Println("\nAvailable bastion instances:")
		for i, inst := range bastionInstances {
			fmt.Printf("  %d. %s (%s)\n", i+1, inst.Name, inst.Instance)
		}

		instSelection, err := askForLine("\nSelect bastion instance number: ")
		if err != nil {
			return err
		}

		instIndex, err := strconv.Atoi(strings.TrimSpace(instSelection))
		if err != nil || instIndex < 1 || instIndex > len(bastionInstances) {
			return fmt.Errorf("invalid selection")
		}

		selectedBastionInstance = bastionInstances[instIndex-1]
	}

	// Update bastion configuration
	updatedBastion := Bastion{
		ID:               existingBastionID,
		Name:             targetBastionName,
		Profile:          currentProfile,
		Instance:         selectedBastionInstance.Instance,
		Filter:           filter,
		KeepAliveSeconds: existingBastion.KeepAliveSeconds,
		NoReconnect:      existingBastion.NoReconnect,
	}

	if selectedDB != nil {
		updatedBastion.Host = selectedDB.Endpoint
		updatedBastion.Port = selectedDB.Port
	} else {
		updatedBastion.Host = existingBastion.Host
		updatedBastion.Port = existingBastion.Port
	}

	updatedBastion.LocalPort = existingBastion.LocalPort

	// Save to configuration
	profileInfo.Bastions[targetBastionName] = updatedBastion
	profileInfo.Name = currentProfile
	config.Profiles[currentProfile] = profileInfo

	// Update ID lookup map
	if config.BastionLookup == nil {
		config.BastionLookup = make(map[string]BastionLookup)
	}

	config.BastionLookup[existingBastionID] = BastionLookup{
		Profile: currentProfile,
		Name:    targetBastionName,
	}

	fmt.Printf("\nBastion '%s' (ID: %s) updated successfully!\n", targetBastionName, existingBastionID)

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// partitionSetBastionArgs splits args into flag tokens (consumed as flag+value pairs) and bare
// positional arguments. This allows mixing a positional bastion name with flags in any order,
// e.g. "my-bastion --port 5433" or "--port 5433 my-bastion".
// partitionBastionArgs splits arguments into flag tokens and positionals so that
// flags may appear after the bastion name, which Go's flag package rejects.
// Every bastion flag takes a value, so consuming the token after a flag is safe.
func partitionBastionArgs(args []string) (forFlagSet []string, positionals []string) {
	i := 0

	for i < len(args) {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			if strings.Contains(a, "=") {
				// --flag=value form: single self-contained token
				forFlagSet = append(forFlagSet, a)
				i++
			} else {
				// --flag value form: consume the next token as the value
				forFlagSet = append(forFlagSet, a)
				i++

				if i < len(args) && !strings.HasPrefix(args[i], "-") {
					forFlagSet = append(forFlagSet, args[i])
					i++
				}
			}
		} else {
			positionals = append(positionals, a)
			i++
		}
	}

	return forFlagSet, positionals
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func setBastion(args []string, config *Configuration) error {
	flagTokens, positionals := partitionBastionArgs(args)

	flagSet := flag.NewFlagSet("bastions set", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")
	hostFlag := flagSet.String("host", "", "--host <remote host>")
	portFlag := flagSet.Int("port", 0, "--port <remote port>")
	localPortFlag := flagSet.Int("local-port", 0, "--local-port <local port>")
	filterFlag := flagSet.String("filter", "", "--filter <filter text>")
	filterShort := flagSet.String("f", "", "--filter <filter text>")
	keepAliveFlag := flagSet.String("keepalive", "", "--keepalive <seconds|off>")
	reconnectFlag := flagSet.String("reconnect", "", "--reconnect <on|off>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:")
		fmt.Println("    awsdo bastions set [--profile <aws cli profile>] <bastion name>")
		fmt.Println("                      [--host <remote host>] [--port <remote port>]")
		fmt.Println("                      [--local-port <local port>] [--filter <filter text>]")
		fmt.Println("                      [--keepalive <seconds|off>] [--reconnect <on|off>]")
	}

	if err := flagSet.Parse(flagTokens); err != nil {
		return nil
	}

	if *hostFlag == "" && *portFlag == 0 && *localPortFlag == 0 && *filterFlag == "" && *filterShort == "" && *keepAliveFlag == "" && *reconnectFlag == "" {
		flagSet.Usage()
		return fmt.Errorf("at least one field must be specified: --host, --port, --local-port, --filter, --keepalive, or --reconnect")
	}

	var targetBastionName string
	if len(positionals) > 0 {
		targetBastionName = positionals[0]
	} else {
		input, err := askForLine("Enter bastion name: ")
		if err != nil {
			return err
		}
		targetBastionName = strings.TrimSpace(input)
		if targetBastionName == "" {
			return fmt.Errorf("bastion name is required")
		}
	}

	profileExplicit := *profile != "" || *profileShort != ""
	var currentProfile string
	var err error

	if profileExplicit {
		currentProfile, err = ensureProfile(config, profile, profileShort)
		if err != nil {
			return err
		}
	} else {
		matches := findBastionsByNameAcrossProfiles(config, targetBastionName)
		switch len(matches) {
		case 0:
			return fmt.Errorf("no configured bastion named '%s' in any profile", targetBastionName)
		case 1:
			currentProfile = matches[0].ProfileKey
		default:
			chosen, err := promptChooseAmongBastionMatches(matches)
			if err != nil {
				return err
			}
			currentProfile = chosen.ProfileKey
		}
	}

	profileInfo := config.Profiles[currentProfile]
	existingBastion, exists := profileInfo.Bastions[targetBastionName]
	if !exists {
		return fmt.Errorf("bastion '%s' not found in profile '%s'", targetBastionName, currentProfile)
	}

	if *hostFlag != "" {
		existingBastion.Host = *hostFlag
	}
	if *portFlag != 0 {
		existingBastion.Port = *portFlag
	}
	if *localPortFlag != 0 {
		existingBastion.LocalPort = *localPortFlag
	}
	filter := *filterFlag
	if *filterShort != "" {
		filter = *filterShort
	}
	if filter != "" {
		existingBastion.Filter = filter
	}
	if *keepAliveFlag != "" {
		keepAliveSeconds, err := parseKeepAliveSetting(*keepAliveFlag)
		if err != nil {
			return err
		}
		existingBastion.KeepAliveSeconds = keepAliveSeconds
	}
	if *reconnectFlag != "" {
		noReconnect, err := parseReconnectSetting(*reconnectFlag)
		if err != nil {
			return err
		}
		existingBastion.NoReconnect = noReconnect
	}

	profileInfo.Bastions[targetBastionName] = existingBastion
	profileInfo.Name = currentProfile
	config.Profiles[currentProfile] = profileInfo

	fmt.Printf("\nBastion '%s' updated successfully!\n", targetBastionName)
	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func startBastionTunnel(args []string, config *Configuration) error {
	flagTokens, positionals := partitionBastionArgs(args)

	flagSet := flag.NewFlagSet("bastion", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")
	bastionNameFull := flagSet.String("name", "", "--name <bastion name>")
	bastionNameShort := flagSet.String("n", "", "-n <bastion name>")
	keepAliveFlag := flagSet.String("keepalive", "", "--keepalive <seconds|off>")
	reconnectFlag := flagSet.String("reconnect", "", "--reconnect <on|off>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:")
		fmt.Println("    awsdo bastion [--profile <aws cli profile>] [--name <bastion name>]")
		fmt.Println("                    [--instance <instance id>] [--host <remote host>]")
		fmt.Println("                    [--port <remote port>] [--local <local port>]")
		fmt.Println("                    [--keepalive <seconds|off>] [--reconnect <on|off>]")
	}

	if err := flagSet.Parse(flagTokens); err != nil {
		return nil
	}

	// Validate the session settings before doing any AWS work, so a typo does
	// not cost a login round trip.
	keepAliveOverride := 0
	if *keepAliveFlag != "" {
		parsedKeepAlive, err := parseKeepAliveSetting(*keepAliveFlag)

		if err != nil {
			return err
		}

		keepAliveOverride = parsedKeepAlive
	}

	reconnectOverridden := *reconnectFlag != ""
	noReconnectOverride := false

	if reconnectOverridden {
		parsedReconnect, err := parseReconnectSetting(*reconnectFlag)

		if err != nil {
			return err
		}

		noReconnectOverride = parsedReconnect
	}

	// Handle bastion name lookup logic
	var bastion Bastion
	var currentProfile string
	var err error
	var bastionName string

	switch {
	case len(positionals) > 0:
		bastionName = positionals[0]
	case *bastionNameFull != "":
		bastionName = *bastionNameFull
	case *bastionNameShort != "":
		bastionName = *bastionNameShort
	}

	if bastionName != "" {
		// If profile is specified, look only in that profile
		if *profile != "" || *profileShort != "" {
			currentProfile, err = ensureProfile(config, profile, profileShort)
			if err != nil {
				return err
			}

			profileInfo := config.Profiles[currentProfile]

			if profileInfo.Bastions == nil {
				profileInfo.Bastions = make(map[string]Bastion)
			}

			selectedBastion, err := selectBastionByName(profileInfo, bastionName)

			if err != nil {
				return fmt.Errorf("bastion '%s' not found in profile '%s'", bastionName, currentProfile)
			}

			bastion = selectedBastion
		} else {
			// No profile specified - first check default profile, then search all profiles
			if config.DefaultProfile != "" {
				// Try default profile first
				if profileInfo, exists := config.Profiles[config.DefaultProfile]; exists {
					if profileInfo.Bastions != nil {
						if selectedBastion, err := selectBastionByName(profileInfo, bastionName); err == nil {
							bastion = selectedBastion
							currentProfile = config.DefaultProfile
						}
					}
				}
			}

			// If not found in default profile, search all profiles (skip default if already checked)
			if bastion.Instance == "" {
				found := false

				if config.Profiles != nil {
					for profileName, profileInfo := range config.Profiles {
						// Skip default profile if we already checked it
						if profileName == config.DefaultProfile {
							continue
						}

						if profileInfo.Bastions != nil {
							if selectedBastion, err := selectBastionByName(profileInfo, bastionName); err == nil {
								bastion = selectedBastion

								// Ensure Profile field is set
								if bastion.Profile == "" {
									bastion.Profile = profileName
								}

								currentProfile = profileName
								found = true
								break
							}
						}
					}
				}

				if !found {
					return fmt.Errorf("bastion '%s' not found in any profile", bastionName)
				}
			} else {
				// Ensure Profile field is set when found in default profile
				if bastion.Profile == "" {
					bastion.Profile = currentProfile
				}
			}
		}
	} else {
		// No name specified - use existing logic
		currentProfile, err = ensureProfile(config, profile, profileShort)
		if err != nil {
			return err
		}

		profileInfo := config.Profiles[currentProfile]

		if profileInfo.Bastions == nil {
			profileInfo.Bastions = make(map[string]Bastion)
		}

		// Try to get bastion from saved configuration
		if len(profileInfo.Bastions) > 0 {
			selectedBastion, err := selectBastionByName(profileInfo, "")

			if err == nil {
				bastion = selectedBastion
			}
		}
	}

	// Check if Session Manager plugin is installed
	pluginCheck := exec.Command("session-manager-plugin")

	if err := pluginCheck.Run(); err != nil {
		return fmt.Errorf("AWS Session Manager plugin is not installed. Please install it first")
	}

	commandArgs := []string{
		"ssm",
		"start-session",
		"--target",
		bastion.Instance,
		"--document-name",
		"AWS-StartPortForwardingSessionToRemoteHost",
		"--parameters",
		fmt.Sprintf(`host="%s",portNumber="%d",localPortNumber="%d"`, bastion.Host, bastion.Port, bastion.LocalPort),
	}

	// Use profile from bastion if available, otherwise use currentProfile
	bastionProfile := currentProfile

	if bastion.Profile != "" {
		bastionProfile = bastion.Profile
	}

	if len(bastionProfile) != 0 {
		commandArgs = append(commandArgs, "--profile", bastionProfile)
	}

	// Ensure that we're logged in before running the command
	if !isLoggedIn(bastionProfile) {
		args := []string{}

		if len(bastionProfile) != 0 {
			args = append(args, "--profile", bastionProfile)
		}

		login(args, config)
	}

	keepAliveSeconds := bastion.KeepAliveSeconds
	if *keepAliveFlag != "" {
		keepAliveSeconds = keepAliveOverride
	}

	reconnect := !bastion.NoReconnect
	if reconnectOverridden {
		reconnect = !noReconnectOverride
	}

	keepAlive := keepAliveInterval(keepAliveSeconds)

	reconnectLabel := "on"
	if !reconnect {
		reconnectLabel = "off"
	}

	msg := fmt.Sprintf("Starting bastion tunnel to %s%s%s \non port %d using profile %s%s%s", greenColor, bastion.Host, resetColor, bastion.Port, greenColor, bastion.Profile, resetColor)

	fmt.Println("\n-----------------------------------------------------------------------------------------------")
	fmt.Println(msg)
	fmt.Println("-----------------------------------------------------------------------------------------------")

	fmt.Printf("\nStarting port forwarding session to %s:%d via bastion %s...\n", bastion.Host, bastion.LocalPort, bastion.Instance)
	fmt.Printf("Keepalive: %s    Auto-reconnect: %s\n", describeKeepAlive(keepAlive), reconnectLabel)
	fmt.Println("Press Ctrl-C to stop the tunnel and return to the REPL.")

	// Set up signal handling to catch Ctrl-C
	signalChan := make(chan os.Signal, 1)
	setupSignalHandler(signalChan)
	defer signal.Stop(signalChan)

	consecutiveFailures := 0

	for {
		outcome, duration, err := runTunnelSession(commandArgs, bastion.LocalPort, keepAlive, signalChan)

		switch outcome {
		case tunnelStoppedByUser:
			return err

		case tunnelTargetNotConnected:
			if !confirmPrompt(fmt.Sprintf("\nBastion '%s' is no longer connected. Refresh its configuration?", bastion.Name)) {
				return nil
			}

			updateArgs := []string{bastion.Name}

			if bastionProfile != "" {
				updateArgs = append([]string{"--profile", bastionProfile}, updateArgs...)
			}

			if updateErr := updateBastion(updateArgs, config); updateErr != nil {
				return updateErr
			}

			return startBastionTunnel(args, config)
		}

		if !reconnect {
			return err
		}

		if duration >= stableSessionDuration {
			consecutiveFailures = 0
		} else {
			consecutiveFailures++
		}

		// Repeated instant failures mean something the tunnel cannot recover
		// from on its own, so stop instead of spinning.
		if consecutiveFailures > maxRapidFailures {
			if err != nil {
				return err
			}

			return fmt.Errorf("bastion tunnel ended %d times without staying up; giving up", consecutiveFailures)
		}

		if err != nil {
			fmt.Printf("\nTunnel dropped: %v\n", err)
		} else {
			fmt.Println("\nTunnel closed by AWS.")
		}

		delay := reconnectDelay(consecutiveFailures)
		fmt.Printf("Reconnecting in %s... (Ctrl-C to stop)\n", delay)

		if interrupted := waitBeforeReconnect(delay, signalChan); interrupted {
			fmt.Println("\nStopping bastion tunnel...")
			return nil
		}

		// Sessions also end when SSO credentials expire.
		if !isLoggedIn(bastionProfile) {
			loginArgs := []string{}

			if bastionProfile != "" {
				loginArgs = append(loginArgs, "--profile", bastionProfile)
			}

			if loginErr := login(loginArgs, config); loginErr != nil {
				return loginErr
			}
		}

		waitForLocalPortRelease(bastion.LocalPort, portReleaseTimeout)
	}
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func removeBastion(args []string, config *Configuration) error {
	flagSet := flag.NewFlagSet("bastions remove", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")
	bastionName := flagSet.String("name", "", "--name <bastion name>")
	bastionNameShort := flagSet.String("n", "", "--name <bastion name>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo bastions remove [--profile <aws cli profile>] [--name <bastion name>]")
	}

	if err := flagSet.Parse(args); err != nil {
		return nil
	}

	currentProfile, err := ensureProfile(config, profile, profileShort)
	if err != nil {
		return err
	}

	profileInfo := config.Profiles[currentProfile]

	if len(profileInfo.Bastions) == 0 {
		return fmt.Errorf("no bastions configured for profile '%s'", currentProfile)
	}

	// Get bastion name
	var targetBastionName string

	switch {
	case *bastionName != "":
		targetBastionName = *bastionName
	case *bastionNameShort != "":
		targetBastionName = *bastionNameShort
	case flagSet.NArg() > 0:
		targetBastionName = flagSet.Arg(0)
	default:
		// Prompt for bastion name
		nameInput, err := askForLine("Enter bastion name to remove: ")
		if err != nil {
			return err
		}
		targetBastionName = strings.TrimSpace(nameInput)

		if targetBastionName == "" {
			return fmt.Errorf("bastion name is required")
		}
	}

	// Check if bastion exists
	existingBastion, exists := profileInfo.Bastions[targetBastionName]
	if !exists {
		return fmt.Errorf("bastion '%s' not found in profile '%s'", targetBastionName, currentProfile)
	}

	// Display bastion information
	fmt.Printf("\nBastion to remove:\n")
	fmt.Printf("  Name:       %s\n", targetBastionName)
	fmt.Printf("  ID:         %s\n", existingBastion.ID)
	fmt.Printf("  Profile:    %s\n", existingBastion.Profile)
	fmt.Printf("  Instance:   %s\n", existingBastion.Instance)
	fmt.Printf("  Host:       %s\n", existingBastion.Host)
	fmt.Printf("  Port:       %d\n", existingBastion.Port)
	fmt.Printf("  Local Port: %d\n", existingBastion.LocalPort)

	// Ask for confirmation
	if !confirmPrompt("\nAre you sure you want to remove this bastion?") {
		fmt.Println("Removal cancelled.")
		return nil
	}

	// Remove from Bastions map
	delete(profileInfo.Bastions, targetBastionName)

	// If this was the default bastion, clear the DefaultBastion field
	if profileInfo.DefaultBastion == targetBastionName {
		profileInfo.DefaultBastion = ""
	}

	// Remove from BastionLookup map if ID exists
	if existingBastion.ID != "" && config.BastionLookup != nil {
		delete(config.BastionLookup, existingBastion.ID)
	}

	// Update profile in config
	profileInfo.Name = currentProfile
	config.Profiles[currentProfile] = profileInfo

	fmt.Printf("\nBastion '%s' removed successfully!\n", targetBastionName)

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func renameBastion(args []string, config *Configuration) error {
	flagSet := flag.NewFlagSet("bastions rename", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo bastions rename [--profile <aws cli profile>] <old name> <new name>")
	}

	if err := flagSet.Parse(args); err != nil {
		return nil
	}

	positionals := flagSet.Args()
	if len(positionals) > 2 {
		return fmt.Errorf("too many arguments: expected <old name> <new name>")
	}

	var oldName, newName string

	if len(positionals) >= 1 {
		oldName = positionals[0]
	} else {
		input, err := askForLine("Enter current bastion name: ")
		if err != nil {
			return err
		}
		oldName = strings.TrimSpace(input)
		if oldName == "" {
			return fmt.Errorf("current bastion name is required")
		}
	}

	if len(positionals) == 2 {
		newName = positionals[1]
	} else {
		input, err := askForLine("Enter new bastion name: ")
		if err != nil {
			return err
		}
		newName = strings.TrimSpace(input)
		if newName == "" {
			return fmt.Errorf("new bastion name is required")
		}
	}

	if oldName == newName {
		return fmt.Errorf("new name is the same as the current name")
	}

	profileExplicit := *profile != "" || *profileShort != ""

	var currentProfile string
	var err error

	if profileExplicit {
		currentProfile, err = ensureProfile(config, profile, profileShort)
		if err != nil {
			return err
		}
	} else {
		matches := findBastionsByNameAcrossProfiles(config, oldName)
		switch len(matches) {
		case 0:
			return fmt.Errorf("no configured bastion named '%s' in any profile", oldName)
		case 1:
			currentProfile = matches[0].ProfileKey
		default:
			chosen, err := promptChooseAmongBastionMatches(matches)
			if err != nil {
				return err
			}
			currentProfile = chosen.ProfileKey
		}
	}

	profileInfo, ok := config.Profiles[currentProfile]
	if !ok {
		return fmt.Errorf("profile '%s' not found", currentProfile)
	}

	if profileInfo.Bastions == nil {
		return fmt.Errorf("no bastions configured for profile '%s'", currentProfile)
	}

	existingBastion, exists := profileInfo.Bastions[oldName]
	if !exists {
		return fmt.Errorf("bastion '%s' not found in profile '%s'", oldName, currentProfile)
	}

	if _, conflicts := profileInfo.Bastions[newName]; conflicts {
		return fmt.Errorf("bastion '%s' already exists in profile '%s'", newName, currentProfile)
	}

	existingBastion.Name = newName
	profileInfo.Bastions[newName] = existingBastion
	delete(profileInfo.Bastions, oldName)

	if profileInfo.DefaultBastion == oldName {
		profileInfo.DefaultBastion = newName
	}

	if existingBastion.ID != "" {
		if config.BastionLookup == nil {
			config.BastionLookup = make(map[string]BastionLookup)
		}
		config.BastionLookup[existingBastion.ID] = BastionLookup{
			Profile: currentProfile,
			Name:    newName,
		}
	}

	profileInfo.Name = currentProfile
	config.Profiles[currentProfile] = profileInfo

	fmt.Printf("\nBastion '%s' renamed to '%s' in profile '%s'.\n", oldName, newName, currentProfile)

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func selectBastionByName(profileInfo Profile, name string) (Bastion, error) {
	if len(profileInfo.Bastions) == 0 {
		return Bastion{}, fmt.Errorf("no bastions configured for this profile")
	}

	// If name is provided, use it
	if name != "" {
		if bastion, exists := profileInfo.Bastions[name]; exists {
			return bastion, nil
		}

		return Bastion{}, fmt.Errorf("bastion '%s' not found", name)
	}

	// If no name provided, try default
	if profileInfo.DefaultBastion != "" {
		if bastion, exists := profileInfo.Bastions[profileInfo.DefaultBastion]; exists {
			return bastion, nil
		}
	}

	// If only one bastion exists, use it
	if len(profileInfo.Bastions) == 1 {
		for _, bastion := range profileInfo.Bastions {
			return bastion, nil
		}
	}

	// Multiple bastions exist, need to specify name
	return Bastion{}, fmt.Errorf("multiple bastions available, please specify --name")
}
