package cachecheck

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func writeStore(t *testing.T, content string) string {
	t.Helper()

	filename := filepath.Join(t.TempDir(), "store.yaml")
	if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	return filename
}

func countIssues(issues []Issue, kind string) int {
	count := 0

	for _, issue := range issues {
		if issue.Kind == kind {
			count++
		}
	}

	return count
}

func hasIssue(issues []Issue, kind string) bool {
	return countIssues(issues, kind) > 0
}

func TestIntegerValue(t *testing.T) {
	tests := []struct {
		name   string
		value  interface{}
		want   int64
		wantOK bool
	}{
		{"int", int(123), 123, true},
		{"int32", int32(123), 123, true},
		{"int64", int64(123), 123, true},
		{"uint", uint(123), 123, true},
		{"uint64", uint64(123), 123, true},
		{"zero", 0, 0, true},
		{"negative", -123, -123, true},
		{"string", "123", 0, false},
		{"float", float64(123), 0, false},
		{"nil", nil, 0, false},
		{"uint64 overflow", uint64(^uint64(0)>>1) + 1, 0, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := integerValue(test.value)

			if got != test.want || ok != test.wantOK {
				t.Errorf(
					"integerValue(%v) = (%d, %t), want (%d, %t)",
					test.value, got, ok, test.want, test.wantOK,
				)
			}
		})
	}
}

func TestValidURL(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{"https://example.com/document.pdf", true},
		{"http://example.com/document.pdf", true},
		{"https://example.com/", true},
		{"ftp://example.com/document.pdf", false},
		{"file:///document.pdf", false},
		{"example.com/document.pdf", false},
		{"https:///document.pdf", false},
		{"https://", false},
		{" https://example.com/document.pdf", false},
		{"https://example.com/document.pdf ", false},
		{"https://example.com/my document.pdf", false},
		{"", false},
	}

	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			if got := validURL(test.value); got != test.want {
				t.Errorf("validURL(%q) = %t, want %t", test.value, got, test.want)
			}
		})
	}
}

func TestValidMD5Key(t *testing.T) {
	tests := []struct {
		key  string
		want bool
	}{
		{"https://example.com/document.pdf", true},
		{"http://example.com/document.pdf", true},
		{"DEC_0001//DOCUMENTS/document.pdf", true},
		{"DEC//DOCUMENTS/document.pdf", true},
		{"DEC-ARCHIVE_2023//DOCUMENTS/document.pdf", true},
		{"DEC_0001//document.pdf", true},

		{"", false},
		{"DEC_0001", false},
		{"DEC_0001/", false},
		{"DEC_0001//", false},
		{"DEC_0001///document.pdf", false},
		{"DEC_0001//../document.pdf", false},
		{"DEC_0001//DOCUMENTS/../document.pdf", false},
		{"DEC_0001//./document.pdf", false},
		{"DEC_0001//DOCUMENTS/./document.pdf", false},
		{"DEC_0001//DOCUMENTS\\document.pdf", false},
		{"DEC_0001///absolute/path.pdf", false},
		{"DEC_0001//DOCUMENTS/document.pdf ", true},
		{"DEC_0001//DOCUMENTS//document.pdf", false},
		{"DEC_00001//document.pdf", false},
		{"DEC_000//document.pdf", false},
		{"1DEC_0001//document.pdf", false},
		{"DEC_0001//document.pdf", true},
	}

	for _, test := range tests {
		t.Run(test.key, func(t *testing.T) {
			if got := validMD5Key(test.key); got != test.want {
				t.Errorf("validMD5Key(%q) = %t, want %t", test.key, got, test.want)
			}
		})
	}
}

func TestLoadMD5Store(t *testing.T) {
	filename := writeStore(t, `
https://example.com/document.pdf: ABCDEF0123456789ABCDEF0123456789
DEC_0001//DOCUMENTS/document.pdf: 0123456789abcdef0123456789abcdef
`)

	data, issues := loadMD5Store(filename)

	if len(issues) != 0 {
		t.Fatalf("loadMD5Store() returned unexpected issues: %+v", issues)
	}

	if len(data) != 2 {
		t.Fatalf("loadMD5Store() returned %d entries, want 2", len(data))
	}

	if got := data["https://example.com/document.pdf"]; got != "abcdef0123456789abcdef0123456789" {
		t.Errorf("uppercase MD5 was not normalised: got %q", got)
	}
}

func TestLoadMD5StoreInvalidEntries(t *testing.T) {
	filename := writeStore(t, `
https://example.com/valid.pdf: 0123456789abcdef0123456789abcdef
https://example.com/bad-checksum.pdf: not-an-md5
https://example.com/numeric-value.pdf: 123
" https://example.com/padded-key.pdf": 0123456789abcdef0123456789abcdef
DEC_0001//../traversal.pdf: 0123456789abcdef0123456789abcdef
`)

	data, issues := loadMD5Store(filename)

	if len(data) != 1 {
		t.Errorf("loadMD5Store() returned %d valid entries, want 1", len(data))
	}

	if !hasIssue(issues, "md5") {
		t.Error("loadMD5Store() did not report invalid checksum")
	}

	if !hasIssue(issues, "value") {
		t.Error("loadMD5Store() did not report invalid value")
	}

	if countIssues(issues, "key") != 2 {
		t.Errorf("loadMD5Store() reported %d key issues, want 2", countIssues(issues, "key"))
	}
}

func TestLoadMD5StoreDuplicateKeys(t *testing.T) {
	filename := writeStore(t, `
https://example.com/document.pdf: 0123456789abcdef0123456789abcdef
https://example.com/document.pdf: abcdef0123456789abcdef0123456789
`)

	data, issues := loadMD5Store(filename)

	if len(data) != 1 {
		t.Errorf("loadMD5Store() returned %d entries, want 1", len(data))
	}

	if !hasIssue(issues, "duplicate-key") {
		t.Error("loadMD5Store() did not report duplicate key")
	}
}

func TestLoadMD5StoreNonStringKey(t *testing.T) {
	filename := writeStore(t, `
123: 0123456789abcdef0123456789abcdef
https://example.com/document.pdf: 0123456789abcdef0123456789abcdef
`)

	data, issues := loadMD5Store(filename)

	if len(data) != 1 {
		t.Errorf("loadMD5Store() returned %d entries, want 1", len(data))
	}

	if !hasIssue(issues, "key") {
		t.Error("loadMD5Store() did not report non-string key")
	}
}

func TestLoadMD5StoreInvalidYAML(t *testing.T) {
	filename := writeStore(t, "invalid: [yaml")

	data, issues := loadMD5Store(filename)

	if len(data) != 0 {
		t.Errorf("loadMD5Store() returned %d entries, want 0", len(data))
	}

	if len(issues) != 1 || issues[0].Kind != "yaml" {
		t.Errorf("loadMD5Store() issues = %+v, want one YAML issue", issues)
	}
}

func TestLoadMD5StoreMissingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.yaml")

	data, issues := loadMD5Store(filename)

	if len(data) != 0 {
		t.Errorf("loadMD5Store() returned %d entries, want 0", len(data))
	}

	if len(issues) != 1 || issues[0].Kind != "file" {
		t.Errorf("loadMD5Store() issues = %+v, want one file issue", issues)
	}
}

func TestLoadFileSizeStore(t *testing.T) {
	filename := writeStore(t, `
https://example.com/one.pdf: 123
https://example.com/two.pdf: 456
https://example.com/zero.pdf: 0
`)

	data, issues := loadFileSizeStore(filename)

	if len(issues) != 0 {
		t.Fatalf("loadFileSizeStore() returned unexpected issues: %+v", issues)
	}

	if len(data) != 3 {
		t.Fatalf("loadFileSizeStore() returned %d entries, want 3", len(data))
	}

	if data["https://example.com/one.pdf"] != 123 {
		t.Errorf("unexpected size for one.pdf: %d", data["https://example.com/one.pdf"])
	}

	if data["https://example.com/zero.pdf"] != 0 {
		t.Errorf("unexpected size for zero.pdf: %d", data["https://example.com/zero.pdf"])
	}
}

func TestLoadFileSizeStoreInvalidEntries(t *testing.T) {
	filename := writeStore(t, `
https://example.com/valid.pdf: 123
https://example.com/negative.pdf: -1
https://example.com/string.pdf: "123"
https://example.com/float.pdf: 12.5
not-a-url: 123
" https://example.com/padded-url.pdf": 123
`)

	data, issues := loadFileSizeStore(filename)

	if len(data) != 1 {
		t.Errorf("loadFileSizeStore() returned %d valid entries, want 1", len(data))
	}

	if countIssues(issues, "value") != 3 {
		t.Errorf("loadFileSizeStore() reported %d value issues, want 3", countIssues(issues, "value"))
	}

	if countIssues(issues, "key") != 2 {
		t.Errorf("loadFileSizeStore() reported %d key issues, want 2", countIssues(issues, "key"))
	}
}

func TestLoadFileSizeStoreDuplicateKeys(t *testing.T) {
	filename := writeStore(t, `
https://example.com/document.pdf: 123
https://example.com/document.pdf: 456
`)

	data, issues := loadFileSizeStore(filename)

	if len(data) != 1 {
		t.Errorf("loadFileSizeStore() returned %d entries, want 1", len(data))
	}

	if !hasIssue(issues, "duplicate-key") {
		t.Error("loadFileSizeStore() did not report duplicate key")
	}
}

func TestLoadFileSizeStoreNonStringKey(t *testing.T) {
	filename := writeStore(t, `
123: 456
https://example.com/document.pdf: 123
`)

	data, issues := loadFileSizeStore(filename)

	if len(data) != 1 {
		t.Errorf("loadFileSizeStore() returned %d entries, want 1", len(data))
	}

	if !hasIssue(issues, "key") {
		t.Error("loadFileSizeStore() did not report non-string key")
	}
}

func TestLoadFileSizeStoreInvalidYAML(t *testing.T) {
	filename := writeStore(t, "invalid: [yaml")

	data, issues := loadFileSizeStore(filename)

	if len(data) != 0 {
		t.Errorf("loadFileSizeStore() returned %d entries, want 0", len(data))
	}

	if len(issues) != 1 || issues[0].Kind != "yaml" {
		t.Errorf("loadFileSizeStore() issues = %+v, want one YAML issue", issues)
	}
}

func TestLoadFileSizeStoreMissingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.yaml")

	data, issues := loadFileSizeStore(filename)

	if len(data) != 0 {
		t.Errorf("loadFileSizeStore() returned %d entries, want 0", len(data))
	}

	if len(issues) != 1 || issues[0].Kind != "file" {
		t.Errorf("loadFileSizeStore() issues = %+v, want one file issue", issues)
	}
}

func TestSameBasename(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		want bool
	}{
		{
			name: "same local filename",
			keys: []string{
				"DEC_0001//DOCUMENTS/manual.pdf",
				"DEC_0002//DOCUMENTS/manual.pdf",
			},
			want: true,
		},
		{
			name: "same URL filename",
			keys: []string{
				"https://one.example.com/manual.pdf",
				"https://two.example.com/manual.pdf",
			},
			want: true,
		},
		{
			name: "case and punctuation differences",
			keys: []string{
				"DEC_0001//DOCUMENTS/Service-Manual.PDF",
				"DEC_0002//DOCUMENTS/service_manual.pdf",
			},
			want: true,
		},
		{
			name: "different filename",
			keys: []string{
				"DEC_0001//DOCUMENTS/manual.pdf",
				"DEC_0002//DOCUMENTS/catalogue.pdf",
			},
			want: false,
		},
		{
			name: "different basename after extension removal",
			keys: []string{
				"DEC_0001//DOCUMENTS/manual.pdf",
				"DEC_0002//DOCUMENTS/manual2.pdf",
			},
			want: false,
		},
		{
			name: "single key",
			keys: []string{"DEC_0001//DOCUMENTS/manual.pdf"},
			want: false,
		},
		{
			name: "no keys",
			keys: nil,
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := sameBasename(test.keys); got != test.want {
				t.Errorf("sameBasename(%v) = %t, want %t", test.keys, got, test.want)
			}
		})
	}
}

func TestNormalisedBasename(t *testing.T) {
	tests := []struct {
		key  string
		want string
	}{
		{"https://example.com/Service-Manual.PDF", "servicemanual"},
		{"DEC_0001//DOCUMENTS/Service_Manual.PDF", "servicemanual"},
		{"DEC_0001//DOCUMENTS/Manual 123.pdf", "manual123"},
		{"https://example.com/path/", "path"},
		{"https://example.com/", ""},
	}

	for _, test := range tests {
		t.Run(test.key, func(t *testing.T) {
			if got := normalisedBasename(test.key); got != test.want {
				t.Errorf("normalisedBasename(%q) = %q, want %q", test.key, got, test.want)
			}
		})
	}
}

func TestCheckDuplicateMD5(t *testing.T) {
	checksum := "0123456789abcdef0123456789abcdef"

	tests := []struct {
		name           string
		level          int
		keys           []string
		wantIssues     int
		wantSuppressed int
	}{
		{
			name:  "different filenames at level 2",
			level: 2,
			keys: []string{
				"https://one.example.com/manual.pdf",
				"https://two.example.com/catalogue.pdf",
			},
			wantIssues: 1,
		},
		{
			name:  "matching filenames at level 2",
			level: 2,
			keys: []string{
				"https://one.example.com/manual.pdf",
				"https://two.example.com/manual.pdf",
			},
			wantSuppressed: 1,
		},
		{
			name:  "matching filenames at level 3",
			level: 3,
			keys: []string{
				"https://one.example.com/manual.pdf",
				"https://two.example.com/manual.pdf",
			},
			wantIssues: 1,
		},
		{
			name:  "different filenames at level 3",
			level: 3,
			keys: []string{
				"https://one.example.com/manual.pdf",
				"https://two.example.com/catalogue.pdf",
			},
			wantIssues: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := make(map[string]string)
			for _, key := range test.keys {
				data[key] = checksum
			}

			result := Result{}
			checkDuplicateMD5(data, test.level, &result)

			if got := countIssues(result.Issues, "duplicate-md5"); got != test.wantIssues {
				t.Errorf("duplicate-md5 issues = %d, want %d", got, test.wantIssues)
			}

			if result.SuppressedGroups != test.wantSuppressed {
				t.Errorf(
					"SuppressedGroups = %d, want %d",
					result.SuppressedGroups, test.wantSuppressed,
				)
			}
		})
	}
}

func TestCheckZeroFileSizes(t *testing.T) {
	data := map[string]int64{
		"https://example.com/one.pdf":   123,
		"https://example.com/two.pdf":   456,
		"https://example.com/zero.pdf":  0,
		"https://example.com/zero2.pdf": 0,
	}

	result := Result{}
	checkZeroFileSizes(data, &result)

	if got := countIssues(result.Issues, "zero-size"); got != 2 {
		t.Errorf("zero-size issues = %d, want 2", got)
	}

	for _, issue := range result.Issues {
		if issue.Level != 3 {
			t.Errorf("zero-size issue has level %d, want 3", issue.Level)
		}
	}
}

func TestCheckLevels(t *testing.T) {
	md5Filename := writeStore(t, `
https://one.example.com/manual.pdf: 0123456789abcdef0123456789abcdef
https://two.example.com/manual.pdf: 0123456789abcdef0123456789abcdef
`)

	fileSizeFilename := writeStore(t, `
https://one.example.com/manual.pdf: 123
https://two.example.com/manual.pdf: 0
`)

	tests := []struct {
		level               int
		wantMD5Entries      int
		wantFileSizeEntries int
		wantDuplicates      int
		wantZeroSizes       int
		wantSuppressed      int
	}{
		{
			level:               1,
			wantMD5Entries:      2,
			wantFileSizeEntries: 2,
		},
		{
			level:               2,
			wantMD5Entries:      2,
			wantFileSizeEntries: 2,
			wantDuplicates:      0,
			wantSuppressed:      1,
		},
		{
			level:               3,
			wantMD5Entries:      2,
			wantFileSizeEntries: 2,
			wantDuplicates:      1,
			wantZeroSizes:       1,
		},
	}

	for _, test := range tests {
		t.Run(strconv.Itoa(test.level), func(t *testing.T) {
			result := Check(md5Filename, fileSizeFilename, test.level)

			if result.MD5Entries != test.wantMD5Entries {
				t.Errorf("MD5Entries = %d, want %d", result.MD5Entries, test.wantMD5Entries)
			}

			if result.FileSizeEntries != test.wantFileSizeEntries {
				t.Errorf(
					"FileSizeEntries = %d, want %d",
					result.FileSizeEntries, test.wantFileSizeEntries,
				)
			}

			if got := countIssues(result.Issues, "duplicate-md5"); got != test.wantDuplicates {
				t.Errorf("duplicate-md5 issues = %d, want %d", got, test.wantDuplicates)
			}

			if got := countIssues(result.Issues, "zero-size"); got != test.wantZeroSizes {
				t.Errorf("zero-size issues = %d, want %d", got, test.wantZeroSizes)
			}

			if result.SuppressedGroups != test.wantSuppressed {
				t.Errorf(
					"SuppressedGroups = %d, want %d",
					result.SuppressedGroups, test.wantSuppressed,
				)
			}
		})
	}
}

func TestCheckReportsInvalidEntries(t *testing.T) {
	md5Filename := writeStore(t, `
https://example.com/document.pdf: invalid
`)

	fileSizeFilename := writeStore(t, `
https://example.com/document.pdf: -1
`)

	result := Check(md5Filename, fileSizeFilename, 1)

	if result.MD5Entries != 0 {
		t.Errorf("MD5Entries = %d, want 0", result.MD5Entries)
	}

	if result.FileSizeEntries != 0 {
		t.Errorf("FileSizeEntries = %d, want 0", result.FileSizeEntries)
	}

	if len(result.Issues) != 2 {
		t.Fatalf("Check() returned %d issues, want 2: %+v", len(result.Issues), result.Issues)
	}

	for _, issue := range result.Issues {
		if issue.Level != 1 {
			t.Errorf("issue level = %d, want 1", issue.Level)
		}
	}
}

func TestCheckMissingFiles(t *testing.T) {
	md5Filename := filepath.Join(t.TempDir(), "missing-md5.yaml")
	fileSizeFilename := filepath.Join(t.TempDir(), "missing-filesize.yaml")

	result := Check(md5Filename, fileSizeFilename, 1)

	if result.MD5Entries != 0 {
		t.Errorf("MD5Entries = %d, want 0", result.MD5Entries)
	}

	if result.FileSizeEntries != 0 {
		t.Errorf("FileSizeEntries = %d, want 0", result.FileSizeEntries)
	}

	if countIssues(result.Issues, "file") != 2 {
		t.Errorf("file issues = %d, want 2", countIssues(result.Issues, "file"))
	}
}
