package main

import (
	"flag"
	"fmt"
	"sort"
	"strings"
	"time"
)

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func formatLaunchTime(launchTimeStr string) string {
	if launchTimeStr == "" {
		return "(unknown)"
	}

	// Parse ISO8601 timestamp from AWS
	t, err := time.Parse(time.RFC3339, launchTimeStr)
	if err != nil {
		// If parsing fails, return the original string truncated
		if len(launchTimeStr) > 16 {
			return launchTimeStr[:16]
		}

		return launchTimeStr
	}

	// Format as "YYYY-MM-DD HH:MM"
	return t.Format("2006-01-02 15:04")
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func findInstances(args []string, config *Configuration) error {
	flagSet := flag.NewFlagSet("instances find", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")
	filterFlag := flagSet.String("filter", "", "--filter <filter text>")
	filterShort := flagSet.String("f", "", "--filter <filter text>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo instances find [--profile <aws cli profile>] [--filter <filter text>]")
	}

	if err := flagSet.Parse(args); err != nil {
		return nil
	}

	filter, err := resolveFilter(*filterFlag, *filterShort, "", "Enter filter text: ", false)
	if err != nil {
		return err
	}

	currentProfile, err := ensureProfile(config, profile, profileShort)
	if err != nil {
		return err
	}

	fmt.Printf("\nInstances (%s)\n", currentProfile)

	if err := ensureLoggedIn(currentProfile, config); err != nil {
		return err
	}

	instances, err := queryEC2Instances(currentProfile, filter)
	if err != nil {
		return err
	}

	if len(instances) == 0 {
		fmt.Printf("\nNo EC2 instances found matching filter '%s'.\n\n", filter)
		return nil
	}

	// A single match becomes the profile's "default" instance.
	if len(instances) == 1 {
		profileInfo := config.Profiles[currentProfile]
		profileInfo.Name = currentProfile

		if profileInfo.Instances == nil {
			profileInfo.Instances = make(map[string]Instance)
		}

		profileInfo.Instances["default"] = Instance{
			Name:    "default",
			ID:      instances[0].Instance,
			Profile: currentProfile,
			Host:    instances[0].ConnectHost(),
		}

		config.Profiles[currentProfile] = profileInfo
	}

	printEC2InstanceTable(instances, false)
	fmt.Println()

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func listInstances(args []string, config *Configuration) error {
	flagSet := flag.NewFlagSet("instances list", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo instances list [--profile <aws cli profile>]")
	}

	if err := flagSet.Parse(args); err != nil {
		return nil
	}

	// List all instances across all profiles
	if config.Profiles == nil {
		fmt.Println("\nNo instances configured.")
		fmt.Println()
		return nil
	}

	// Collect all instances grouped by profile
	type instanceRow struct {
		Instance     Instance
		InstanceName string
		InstanceID   string
		IsDefault    bool
	}

	// Map to group instances by profile
	profileGroups := make(map[string][]instanceRow)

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

		if len(profileInfo.Instances) > 0 {
			var instances []instanceRow
			for name, instance := range profileInfo.Instances {
				instances = append(instances, instanceRow{
					Instance:     instance,
					InstanceName: name,
					IsDefault:    profileInfo.DefaultInstance == name,
					InstanceID:   instance.ID,
				})
			}

			// Sort instances by name within this profile
			sort.Slice(instances, func(i, j int) bool {
				return instances[i].InstanceName < instances[j].InstanceName
			})

			profileGroups[profileName] = instances
		}
	}

	if len(profileGroups) == 0 {
		fmt.Println("\nNo instances configured.")
		fmt.Println()
		return nil
	}

	// Get sorted list of profile names
	var profileNames []string

	for profileName := range profileGroups {
		profileNames = append(profileNames, profileName)
	}

	sort.Strings(profileNames)

	rowsByProfile := make(map[string][][]string, len(profileGroups))

	for profileName, instances := range profileGroups {
		for _, row := range instances {
			name := row.InstanceName
			if row.IsDefault {
				name = "*" + name
			}

			rowsByProfile[profileName] = append(rowsByProfile[profileName], []string{name, row.Instance.ID, row.Instance.Host})
		}
	}

	printProfileTables([]string{"Name", "Instance ID", "Host"}, profileNames, rowsByProfile)

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func addInstance(args []string, config *Configuration) error {
	flagSet := flag.NewFlagSet("instances add", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")
	instanceName := flagSet.String("name", "", "--name <instance name>")
	instanceNameShort := flagSet.String("n", "", "--name <instance name>")
	filterFlag := flagSet.String("filter", "", "--filter <filter text>")
	filterShort := flagSet.String("f", "", "--filter <filter text>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo instances add [--profile <aws cli profile>] [--name <instance name>] [--filter <filter text>]")
	}

	if err := flagSet.Parse(args); err != nil {
		return nil
	}

	currentProfile, err := ensureProfile(config, profile, profileShort)
	if err != nil {
		return err
	}

	if err := ensureLoggedIn(currentProfile, config); err != nil {
		return err
	}

	profileInfo := config.Profiles[currentProfile]

	if profileInfo.Instances == nil {
		profileInfo.Instances = make(map[string]Instance)
	}

	// Get filter text
	filter, err := resolveFilter(*filterFlag, *filterShort, "", "Enter filter text: ", false)
	if err != nil {
		return err
	}

	// Query EC2 instances
	fmt.Println("\nQuerying EC2 instances...")
	instances, err := queryEC2Instances(currentProfile, filter)
	if err != nil {
		return fmt.Errorf("failed to query EC2 instances: %v", err)
	}

	if len(instances) == 0 {
		return fmt.Errorf("no EC2 instances found matching filter '%s'", filter)
	}

	fmt.Println("\nAvailable EC2 instances:")
	printEC2InstanceTable(instances, true)

	instIndex, err := askForNumber("\nSelect instance number: ", 1, len(instances))
	if err != nil {
		return err
	}

	selectedInstance := instances[instIndex-1]

	// Get instance name
	var targetInstanceName string
	if *instanceName != "" {
		targetInstanceName = *instanceName
	} else if *instanceNameShort != "" {
		targetInstanceName = *instanceNameShort
	} else {
		nameInput, err := askForLine("\nEnter instance name: ")
		if err != nil {
			return err
		}
		targetInstanceName = strings.TrimSpace(nameInput)

		if targetInstanceName == "" {
			// Generate a default name from instance name
			targetInstanceName = selectedInstance.Name

			if targetInstanceName == "" {
				targetInstanceName = fmt.Sprintf("instance-%d", len(profileInfo.Instances)+1)
			}
		}
	}

	// Check if name already exists
	if _, exists := profileInfo.Instances[targetInstanceName]; exists {
		return fmt.Errorf("instance '%s' already exists in profile '%s'", targetInstanceName, currentProfile)
	}

	host := selectedInstance.ConnectHost()

	// Create instance configuration
	newInstance := Instance{
		Name:    targetInstanceName,
		ID:      selectedInstance.Instance,
		Profile: currentProfile,
		Host:    host,
		Filter:  filter,
	}

	// Save to configuration
	profileInfo.Instances[targetInstanceName] = newInstance
	profileInfo.Name = currentProfile
	config.Profiles[currentProfile] = profileInfo

	fmt.Printf("\nInstance '%s' (ID: %s) added successfully!\n", targetInstanceName, selectedInstance.Instance)

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func updateInstance(args []string, config *Configuration) error {
	flagTokens, positionals := partitionFlagArgs(args)

	flagSet := flag.NewFlagSet("instances update", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")
	filterFlag := flagSet.String("filter", "", "--filter <filter text>")
	filterShort := flagSet.String("f", "", "--filter <filter text>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo instances update [--profile <aws cli profile>] [--filter <filter text>] [<instance name>]")
	}

	if err := flagSet.Parse(flagTokens); err != nil {
		return err
	}

	var targetInstanceName string
	switch {
	case len(positionals) > 1:
		return fmt.Errorf("too many arguments: expected at most one instance name")
	case len(positionals) == 1:
		targetInstanceName = positionals[0]
	default:
		nameInput, err := askForLine("Enter instance name to update: ")
		if err != nil {
			return err
		}
		targetInstanceName = strings.TrimSpace(nameInput)
		if targetInstanceName == "" {
			return fmt.Errorf("instance name is required")
		}
	}

	currentProfile, err := resolveProfileForName(config, profile, profileShort, "instance", targetInstanceName, instanceProfileMatches(config, targetInstanceName))
	if err != nil {
		return err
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

	if err := ensureLoggedIn(currentProfile, config); err != nil {
		return err
	}

	profileInfo := config.Profiles[currentProfile]
	if profileInfo.Instances == nil {
		profileInfo.Instances = make(map[string]Instance)
	}

	existingInstance, exists := profileInfo.Instances[targetInstanceName]
	if !exists {
		return fmt.Errorf("instance '%s' not found in profile '%s'", targetInstanceName, currentProfile)
	}

	filter, err := resolveFilter(*filterFlag, *filterShort, existingInstance.Filter, "Enter instance filter string: ", false)
	if err != nil {
		return err
	}

	fmt.Println("\nQuerying EC2 instances...")
	instances, err := queryEC2Instances(currentProfile, filter)
	if err != nil {
		return err
	}

	if len(instances) == 0 {
		return fmt.Errorf("no EC2 instances found matching filter '%s'", filter)
	}

	fmt.Println("\nAvailable EC2 instances:")
	printEC2InstanceTable(instances, true)

	var selectedInstance EC2Instance

	// Auto-select instance if only one result and no filter provided
	if len(instances) == 1 {
		selectedInstance = instances[0]
		fmt.Printf("\nAutomatically selected instance '%s' (ID: %s) since it's the only result.\n", selectedInstance.Name, selectedInstance.Instance)
	} else {
		instIndex, err := askForNumber("\nSelect instance number: ", 1, len(instances))
		if err != nil {
			return err
		}

		selectedInstance = instances[instIndex-1]
	}

	updatedInstance := Instance{
		Name:    targetInstanceName,
		ID:      selectedInstance.Instance,
		Profile: currentProfile,
		Host:    selectedInstance.ConnectHost(),
		Filter:  filter,
	}

	profileInfo.Instances[targetInstanceName] = updatedInstance
	profileInfo.Name = currentProfile
	config.Profiles[currentProfile] = profileInfo

	fmt.Printf("\nInstance '%s' (ID: %s) updated successfully!\n", targetInstanceName, selectedInstance.Instance)

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func removeInstance(args []string, config *Configuration) error {
	flagSet := flag.NewFlagSet("instances remove", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")
	instanceName := flagSet.String("name", "", "--name <instance name>")
	instanceNameShort := flagSet.String("n", "", "--name <instance name>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo instances remove [--profile <aws cli profile>] [--name <instance name>]")
	}

	if err := flagSet.Parse(args); err != nil {
		return nil
	}

	currentProfile, err := ensureProfile(config, profile, profileShort)
	if err != nil {
		return err
	}

	profileInfo := config.Profiles[currentProfile]

	if len(profileInfo.Instances) == 0 {
		return fmt.Errorf("no instances configured for profile '%s'", currentProfile)
	}

	// Get instance name
	var targetInstanceName string

	switch {
	case *instanceName != "":
		targetInstanceName = *instanceName
	case *instanceNameShort != "":
		targetInstanceName = *instanceNameShort
	case flagSet.NArg() == 1:
		targetInstanceName = flagSet.Arg(0)
	default:
		// Prompt for instance name
		nameInput, err := askForLine("Enter instance name to remove: ")
		if err != nil {
			return err
		}
		targetInstanceName = strings.TrimSpace(nameInput)

		if targetInstanceName == "" {
			return fmt.Errorf("instance name is required")
		}
	}

	// Check if instance exists
	existingInstance, exists := profileInfo.Instances[targetInstanceName]
	if !exists {
		return fmt.Errorf("instance '%s' not found in profile '%s'", targetInstanceName, currentProfile)
	}

	// Display instance information
	fmt.Printf("\nInstance to remove:\n")
	fmt.Printf("  Name:    %s\n", targetInstanceName)
	fmt.Printf("  ID:      %s\n", existingInstance.ID)
	fmt.Printf("  Profile: %s\n", existingInstance.Profile)
	fmt.Printf("  Host:    %s\n", existingInstance.Host)

	// Ask for confirmation
	if !confirmPrompt("\nAre you sure you want to remove this instance?") {
		fmt.Println("Removal cancelled.")
		return nil
	}

	// Remove from Instances map
	delete(profileInfo.Instances, targetInstanceName)

	// If this was the default instance, clear the DefaultInstance field
	if profileInfo.DefaultInstance == targetInstanceName {
		profileInfo.DefaultInstance = ""
	}

	// Update profile in config
	profileInfo.Name = currentProfile
	config.Profiles[currentProfile] = profileInfo

	fmt.Printf("\nInstance '%s' removed successfully!\n", targetInstanceName)

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func renameInstance(args []string, config *Configuration) error {
	flagSet := flag.NewFlagSet("instances rename", flag.ContinueOnError)
	profile := flagSet.String("profile", "", "--profile <aws cli profile>")
	profileShort := flagSet.String("p", "", "--profile <aws cli profile>")

	flagSet.Usage = func() {
		fmt.Println("USAGE:\n    awsdo instances rename [--profile <aws cli profile>] <old name> <new name>")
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
		input, err := askForLine("Enter current instance name: ")
		if err != nil {
			return err
		}
		oldName = strings.TrimSpace(input)
		if oldName == "" {
			return fmt.Errorf("current instance name is required")
		}
	}

	if len(positionals) == 2 {
		newName = positionals[1]
	} else {
		input, err := askForLine("Enter new instance name: ")
		if err != nil {
			return err
		}
		newName = strings.TrimSpace(input)
		if newName == "" {
			return fmt.Errorf("new instance name is required")
		}
	}

	if oldName == newName {
		return fmt.Errorf("new name is the same as the current name")
	}

	currentProfile, err := resolveProfileForName(config, profile, profileShort, "instance", oldName, instanceProfileMatches(config, oldName))
	if err != nil {
		return err
	}

	profileInfo, ok := config.Profiles[currentProfile]
	if !ok {
		return fmt.Errorf("profile '%s' not found", currentProfile)
	}

	if profileInfo.Instances == nil {
		return fmt.Errorf("no instances configured for profile '%s'", currentProfile)
	}

	existingInstance, exists := profileInfo.Instances[oldName]
	if !exists {
		return fmt.Errorf("instance '%s' not found in profile '%s'", oldName, currentProfile)
	}

	if _, conflicts := profileInfo.Instances[newName]; conflicts {
		return fmt.Errorf("instance '%s' already exists in profile '%s'", newName, currentProfile)
	}

	existingInstance.Name = newName
	profileInfo.Instances[newName] = existingInstance
	delete(profileInfo.Instances, oldName)

	if profileInfo.DefaultInstance == oldName {
		profileInfo.DefaultInstance = newName
	}

	profileInfo.Name = currentProfile
	config.Profiles[currentProfile] = profileInfo

	fmt.Printf("\nInstance '%s' renamed to '%s' in profile '%s'.\n", oldName, newName, currentProfile)

	return nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func ensureProfile(config *Configuration, profile *string, profileShort *string) (string, error) {
	// Initialize Profiles map if nil
	if config.Profiles == nil {
		config.Profiles = make(map[string]Profile)
	}

	currentProfile := config.DefaultProfile

	if len(*profile) != 0 {
		currentProfile = *profile
	} else if len(*profileShort) != 0 {
		currentProfile = *profileShort
	}

	// Set the default profile in the configuration if currentProfile is not empty
	// Otherewise fail with an error
	if len(currentProfile) != 0 && currentProfile != config.DefaultProfile {
		config.DefaultProfile = currentProfile

		// Ensure profile exists in map
		if _, exists := config.Profiles[currentProfile]; !exists {
			config.Profiles[currentProfile] = Profile{
				Name:      currentProfile,
				Bastions:  make(map[string]Bastion),
				Instances: make(map[string]Instance),
			}
		}
	} else if len(config.DefaultProfile) == 0 {
		return "", fmt.Errorf("must specify the target profile")
	}

	return currentProfile, nil
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func selectInstanceByName(profileInfo Profile, name string) (Instance, error) {
	if len(profileInfo.Instances) == 0 {
		return Instance{}, fmt.Errorf("no instances configured for this profile")
	}

	// If name is provided, use it
	if name != "" {
		if instance, exists := profileInfo.Instances[name]; exists {
			return instance, nil
		}

		return Instance{}, fmt.Errorf("instance '%s' not found", name)
	}

	// If no name provided, try default
	if profileInfo.DefaultInstance != "" {
		if instance, exists := profileInfo.Instances[profileInfo.DefaultInstance]; exists {
			return instance, nil
		}
	}

	// If only one instance exists, use it
	if len(profileInfo.Instances) == 1 {
		for _, instance := range profileInfo.Instances {
			return instance, nil
		}
	}

	// Multiple instances exist, need to specify name
	return Instance{}, fmt.Errorf("multiple instances available, please specify instance name")
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func selectInstanceByHost(profileInfo Profile, host string) (Instance, error) {
	if len(profileInfo.Instances) == 0 {
		return Instance{}, fmt.Errorf("no instances configured for this profile")
	}

	// Search for instance with matching host
	for _, instance := range profileInfo.Instances {
		if instance.Host == host {
			return instance, nil
		}
	}

	return Instance{}, fmt.Errorf("instance with host '%s' not found", host)
}
