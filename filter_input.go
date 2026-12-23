package main

import (
	"fmt"
	"strings"
)

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// resolveFilter returns the filter text from --filter, then -f, then the saved value, and only then
// asks the user. A blank answer is an error unless allowBlank is set.
func resolveFilter(filterFlag, filterShort, saved, promptText string, allowBlank bool) (string, error) {
	switch {
	case filterFlag != "":
		return filterFlag, nil
	case filterShort != "":
		return filterShort, nil
	case saved != "":
		return saved, nil
	}

	input, err := askForLine(promptText)
	if err != nil {
		return "", err
	}

	filter := strings.TrimSpace(input)
	if filter == "" && !allowBlank {
		return "", fmt.Errorf("filter text cannot be empty")
	}

	return filter, nil
}
