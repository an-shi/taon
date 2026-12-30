package taon

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Columns allows to parse comma separated list of columns
type Columns []string

// Set is a setter for Columns
func (c *Columns) Set(value string) error {
	parts := strings.Split(value, ",")
	*c = append(*c, parts...)
	return nil
}

func (c *Columns) String() string {
	if c == nil {
		return "[]"
	}
	return fmt.Sprintf("[%s]", strings.Join(*c, " "))
}

// resolve expands selectors in the requested order, keeping full paths so
// two nested fields with the same name remain distinguishable.
func (c Columns) resolve(records ...map[string]string) []string {
	if len(c) == 0 {
		if len(records) == 0 {
			return nil
		}
		return slices.Sorted(maps.Keys(records[0]))
	}

	// A nested field may first appear in a later row.
	available := make(map[string]bool)
	for _, record := range records {
		for key := range record {
			available[key] = true
		}
	}
	keys := slices.Sorted(maps.Keys(available))
	seen := make(map[string]bool)
	var columns []string
	for _, name := range c {
		var matches []string
		if !available[name] {
			for _, key := range keys {
				if matchesPath(name, key) {
					matches = append(matches, key)
				}
			}
		}
		if len(matches) == 0 {
			// Keep exact names and the existing blank column for missing keys.
			matches = []string{name}
		}
		for _, key := range matches {
			if !seen[key] {
				columns = append(columns, key)
				seen[key] = true
			}
		}
	}
	return columns
}

func matchesPath(name, key string) bool {
	switch {
	case strings.HasSuffix(name, ".*"):
		return strings.HasPrefix(key, strings.TrimSuffix(name, "*"))
	case strings.HasPrefix(name, "*."):
		return strings.HasSuffix(key, strings.TrimPrefix(name, "*"))
	case !strings.Contains(name, "."):
		return strings.HasSuffix(key, "."+name)
	}
	return false
}
