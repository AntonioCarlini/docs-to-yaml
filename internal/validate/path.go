package validate

import (
	"fmt"
	"path"
	"strings"
)

// ValidateRelativePath checks whether a slash-separated relative path is
// valid and whether each component contains only permitted characters.
func ValidateRelativePath(name string) error {
	if name == "" {
		return fmt.Errorf("relative path is empty")
	}

	if strings.HasPrefix(name, "/") {
		return fmt.Errorf("path %q is absolute", name)
	}

	if path.Clean(name) != name {
		return fmt.Errorf("path %q is not clean", name)
	}

	for _, component := range strings.Split(name, "/") {
		if err := ValidateFilename(component); err != nil {
			return fmt.Errorf("invalid path component in %q: %w", name, err)
		}
	}

	return nil
}
