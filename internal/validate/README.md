
# Validation

This package provides shared validation functions for filenames and relative paths used by the documentation archive tools.

The archive builder and archive checker should use these functions rather than implementing their own filename or path validation rules.

## Filename validation

`ValidateFilename()` checks an individual filename or directory name.

The currently permitted characters are:

- ASCII letters (`A-Z`, `a-z`)
- Digits (`0-9`)
- Underscore (`_`)
- Hyphen (`-`)
- Hash (`#`)
- Full stop (`.`)
- Ampersand (`&`)
- Apostrophe (`'`)
- Parentheses (`(` and `)`)
- Plus (`+`)
- Comma (`,`)
- Square brackets (`[` and `]`)
- Dollar sign (`$`)
- Selected accented Latin characters:
  - `ñ` and `Ñ`
  - `ç` and `Ç`

Spaces and other Unicode characters are not permitted.

The asterisk (`*`) is currently undecided and is not permitted.

Empty names, `.` and `..` are rejected.

Names must be valid UTF-8.

## Relative path validation

`ValidateRelativePath()` checks a slash-separated relative path.

It rejects:

- Empty paths
- Absolute paths
- Paths containing `.` or `..` components
- Repeated or trailing separators
- Components containing disallowed filename characters

Each path component is checked using `ValidateFilename()`.

The path separator is `/`, irrespective of the host operating system.

## Functions

| Function | Purpose |
|---|---|
| `ValidateFilename(name string) error` | Validate one filename or directory name |
| `ValidateRelativePath(name string) error` | Validate a slash-separated relative path |

The functions return errors describing the validation failure. They do not print diagnostics or access the filesystem.
