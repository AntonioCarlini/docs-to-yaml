
package cachecheck

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v2"
)

type Issue struct {
	Level   int
	Kind    string
	Message string
}

type Result struct {
	MD5Entries       int
	FileSizeEntries  int
	SuppressedGroups int
	Issues           []Issue
}

var (
	md5Pattern = regexp.MustCompile(`^[0-9a-fA-F]{32}$`)
	localKeyPattern = regexp.MustCompile(
		`^([A-Za-z][A-Za-z0-9-]*)(?:_([0-9]{4}))?//(.+)$`,
	)
)

// Check reads and checks both cache files. It never modifies them.
func Check(md5Filename string, fileSizeFilename string, level int) Result {
	result := Result{}

	md5Data, md5Issues := loadMD5Store(md5Filename)
	result.Issues = append(result.Issues, md5Issues...)
	result.MD5Entries = len(md5Data)

	fileSizeData, fileSizeIssues := loadFileSizeStore(fileSizeFilename)
	result.Issues = append(result.Issues, fileSizeIssues...)
	result.FileSizeEntries = len(fileSizeData)

	if level >= 2 {
		checkDuplicateMD5(md5Data, level, &result)
	}

	if level >= 3 {
		checkZeroFileSizes(fileSizeData, &result)
	}

	return result
}

func loadMD5Store(filename string) (map[string]string, []Issue) {
	data := make(map[string]string)
	issues := []Issue{}

	content, err := os.ReadFile(filename)
	if err != nil {
		return data, []Issue{{
			Level:   1,
			Kind:    "file",
			Message: fmt.Sprintf("cannot read MD5 store %q: %v", filename, err),
		}}
	}

	var entries yaml.MapSlice
	if err := yaml.Unmarshal(content, &entries); err != nil {
		return data, []Issue{{
			Level:   1,
			Kind:    "yaml",
			Message: fmt.Sprintf("cannot parse MD5 store %q: %v", filename, err),
		}}
	}

	for _, entry := range entries {
		key, ok := entry.Key.(string)
		if !ok {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "key",
				Message: fmt.Sprintf("MD5 store contains a non-string key: %v", entry.Key),
			})
			continue
		}

		if _, exists := data[key]; exists {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "duplicate-key",
				Message: fmt.Sprintf("MD5 store contains duplicate key %q", key),
			})
			continue
		}

		value, ok := entry.Value.(string)
		if !ok {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "value",
				Message: fmt.Sprintf("MD5 value for %q is not a string", key),
			})
			continue
		}

		if strings.TrimSpace(key) == "" || strings.TrimSpace(key) != key {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "key",
				Message: fmt.Sprintf("MD5 store contains an empty or whitespace-padded key: %q", key),
			})
			continue
		}

		if !validMD5Key(key) {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "key",
				Message: fmt.Sprintf("MD5 store contains an invalid URL or local archive key: %q", key),
			})
			continue
		}

		if !md5Pattern.MatchString(value) {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "md5",
				Message: fmt.Sprintf("invalid MD5 checksum for %q: %q", key, value),
			})
			continue
		}

		data[key] = strings.ToLower(value)
	}

	return data, issues
}

func loadFileSizeStore(filename string) (map[string]int64, []Issue) {
	data := make(map[string]int64)
	issues := []Issue{}

	content, err := os.ReadFile(filename)
	if err != nil {
		return data, []Issue{{
			Level:   1,
			Kind:    "file",
			Message: fmt.Sprintf("cannot read file-size store %q: %v", filename, err),
		}}
	}

	var entries yaml.MapSlice
	if err := yaml.Unmarshal(content, &entries); err != nil {
		return data, []Issue{{
			Level:   1,
			Kind:    "yaml",
			Message: fmt.Sprintf("cannot parse file-size store %q: %v", filename, err),
		}}
	}

	for _, entry := range entries {
		key, ok := entry.Key.(string)
		if !ok {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "key",
				Message: fmt.Sprintf("file-size store contains a non-string key: %v", entry.Key),
			})
			continue
		}

		if _, exists := data[key]; exists {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "duplicate-key",
				Message: fmt.Sprintf("file-size store contains duplicate key %q", key),
			})
			continue
		}

		if strings.TrimSpace(key) == "" || strings.TrimSpace(key) != key || !validURL(key) {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "key",
				Message: fmt.Sprintf("file-size store contains an invalid URL key: %q", key),
			})
			continue
		}

		size, ok := integerValue(entry.Value)
		if !ok {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "value",
				Message: fmt.Sprintf("file size for %q is not an integer: %v", key, entry.Value),
			})
			continue
		}

		if size < 0 {
			issues = append(issues, Issue{
				Level:   1,
				Kind:    "value",
				Message: fmt.Sprintf("file size for %q is negative: %d", key, size),
			})
			continue
		}

		data[key] = size
	}

	return data, issues
}

func integerValue(value interface{}) (int64, bool) {
	switch number := value.(type) {
	case int:
		return int64(number), true
	case int64:
		return number, true
	case int32:
		return int64(number), true
	case uint:
		if uint64(number) > uint64(^uint64(0)>>1) {
			return 0, false
		}
		return int64(number), true
	case uint64:
		if number > uint64(^uint64(0)>>1) {
			return 0, false
		}
		return int64(number), true
	case string:
		// Quoted numbers are strings in YAML, not integer values.
		return 0, false
	default:
		_ = strconv.IntSize
		return 0, false
	}
}

func validMD5Key(key string) bool {
	if validURL(key) {
		return true
	}

	match := localKeyPattern.FindStringSubmatch(key)
	if match == nil {
		return false
	}

	relativePath := match[3]
	if strings.Contains(relativePath, `\`) {
		return false
	}

	if path.IsAbs(relativePath) {
		return false
	}

	cleanPath := path.Clean(relativePath)
	if cleanPath == "." || cleanPath == ".." ||
		strings.HasPrefix(cleanPath, "../") {
		return false
	}

	return cleanPath == relativePath
}

func validURL(value string) bool {
	if strings.TrimSpace(value) != value || strings.ContainsAny(value, " \t\r\n") {
		return false
	}

	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}

	return (parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Host != ""
}

func checkDuplicateMD5(data map[string]string, level int, result *Result) {
	groups := make(map[string][]string)

	for key, checksum := range data {
		groups[checksum] = append(groups[checksum], key)
	}

	for checksum, keys := range groups {
		if len(keys) < 2 {
			continue
		}

		plausible := sameBasename(keys)
		if level == 2 && plausible {
			result.SuppressedGroups++
			continue
		}

		kind := "duplicate-md5"
		description := "duplicate MD5 checksum"

		if plausible {
			description += " (matching filenames; likely duplicate placement)"
		} else {
			description += " (different filenames; investigate)"
		}

		result.Issues = append(result.Issues, Issue{
			Level:   2,
			Kind:    kind,
			Message: fmt.Sprintf("%s %s: %s", description, checksum, strings.Join(keys, "; ")),
		})
	}
}

func sameBasename(keys []string) bool {
	if len(keys) < 2 {
		return false
	}

	first := normalisedBasename(keys[0])
	for _, key := range keys[1:] {
		if normalisedBasename(key) != first {
			return false
		}
	}

	return true
}

func normalisedBasename(key string) string {
	name := ""

	if validURL(key) {
		parsed, _ := url.Parse(key)
		name = path.Base(parsed.Path)
	} else {
		match := localKeyPattern.FindStringSubmatch(key)
		if match != nil {
			name = path.Base(match[3])
		}
	}

	name = strings.ToLower(name)
	extension := path.Ext(name)
	name = strings.TrimSuffix(name, extension)

	var normalised strings.Builder
	for _, character := range name {
		if character >= 'a' && character <= 'z' ||
			character >= '0' && character <= '9' {
			normalised.WriteRune(character)
		}
	}

	return normalised.String()
}

func checkZeroFileSizes(data map[string]int64, result *Result) {
	for key, size := range data {
		if size == 0 {
			result.Issues = append(result.Issues, Issue{
				Level:   3,
				Kind:    "zero-size",
				Message: fmt.Sprintf("file-size entry is zero: %s", key),
			})
		}
	}
}
