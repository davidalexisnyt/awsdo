package main

import (
	"fmt"
	"sort"
)

// profileMatch is one profile that holds an entry with the requested name.
type profileMatch struct {
	Profile string
	Detail  string
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func bastionProfileMatches(config *Configuration, name string) []profileMatch {
	var matches []profileMatch

	for profileName, profileInfo := range config.Profiles {
		bastion, ok := profileInfo.Bastions[name]
		if !ok {
			continue
		}

		matches = append(matches, profileMatch{
			Profile: profileName,
			Detail:  fmt.Sprintf("instance=%s  host=%s", bastion.Instance, bastion.Host),
		})
	}

	return sortedProfileMatches(matches)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
func instanceProfileMatches(config *Configuration, name string) []profileMatch {
	var matches []profileMatch

	for profileName, profileInfo := range config.Profiles {
		instance, ok := profileInfo.Instances[name]
		if !ok {
			continue
		}

		matches = append(matches, profileMatch{
			Profile: profileName,
			Detail:  fmt.Sprintf("id=%s  host=%s", instance.ID, instance.Host),
		})
	}

	return sortedProfileMatches(matches)
}

// Map iteration is random; sorting keeps the numbered prompt stable between runs.
func sortedProfileMatches(matches []profileMatch) []profileMatch {
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Profile < matches[j].Profile
	})

	return matches
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// resolveProfileForName picks the profile to operate on for a named bastion or instance. An explicit
// --profile wins; otherwise the profile holding name is used, asking the user when several do.
// kind is "bastion" or "instance", and matches comes from bastionProfileMatches or
// instanceProfileMatches.
func resolveProfileForName(config *Configuration, profile, profileShort *string, kind, name string, matches []profileMatch) (string, error) {
	if *profile != "" || *profileShort != "" {
		return ensureProfile(config, profile, profileShort)
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("no configured %s named '%s' in any profile", kind, name)
	case 1:
		return matches[0].Profile, nil
	}

	fmt.Printf("Multiple configured %ss match this name:\n", kind)
	for i, match := range matches {
		fmt.Printf("  %d. profile=%s  %s\n", i+1, match.Profile, match.Detail)
	}

	choice, err := askForNumber("Select number: ", 1, len(matches))
	if err != nil {
		return "", err
	}

	return matches[choice-1].Profile, nil
}
