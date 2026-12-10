package validate

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ValidateFilename checks whether a filename or directory name contains only
// permitted characters.
func ValidateFilename(name string) error {
	if name == "" {
		return fmt.Errorf("filename is empty")
	}

	if name == "." || name == ".." {
		return fmt.Errorf("filename %q is not permitted", name)
	}

	if !utf8.ValidString(name) {
		return fmt.Errorf("filename %q is not valid UTF-8", name)
	}

	const allowed = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_.-#&'()+,[]$"

	for _, r := range name {
		if strings.ContainsRune(allowed, r) ||
			r == ' ' ||
			r == 'ñ' || r == 'Ñ' ||
			r == 'ç' || r == 'Ç' {
			continue
		}

		return fmt.Errorf("filename %q contains disallowed character %q (U+%04X)", name, r, r)
	}

	return nil
}
