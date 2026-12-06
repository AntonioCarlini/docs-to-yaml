package main

import (
	"docs-to-yaml/internal/document"
	"os"
	"path/filepath"
	"testing"
)

// writeTestGroups writes a set of document groups to a temporary YAML file.
func writeTestGroups(t *testing.T, groups document.DocumentGroupsMap) string {
	t.Helper()

	filename := filepath.Join(t.TempDir(), "documents.yaml")
	if err := document.WriteDocumentGroupsToYaml(groups, filename); err != nil {
		t.Fatalf("WriteDocumentGroupsToYaml() error = %v", err)
	}
	return filename
}

func TestLoadDocuments(t *testing.T) {
	// The same MD5 at different locations must be retained.
	// Repeated filepaths and URLs must be deduplicated.
	// Documents without a location must also be retained.
	file1 := writeTestGroups(t, document.DocumentGroupsMap{
		"group1": {
			Md5: "11111111111111111111111111111111",
			Documents: []Document{
				{Md5: "11111111111111111111111111111111", Filepath: "bitsavers/one.pdf"},
				{Md5: "11111111111111111111111111111111", Filepath: "local/one.pdf"},
			},
		},
		"group2": {
			Md5: "22222222222222222222222222222222",
			Documents: []Document{
				{Md5: "22222222222222222222222222222222", PublicUrl: "https://example.com/two.pdf"},
			},
		},
		"group3": {
			Md5: "33333333333333333333333333333333",
			Documents: []Document{
				{Md5: "33333333333333333333333333333333"},
			},
		},
	})

	file2 := writeTestGroups(t, document.DocumentGroupsMap{
		"group4": {
			Md5: "44444444444444444444444444444444",
			Documents: []Document{
				{Md5: "44444444444444444444444444444444", Filepath: "bitsavers/one.pdf"},
				{Md5: "44444444444444444444444444444444", PublicUrl: "https://example.com/two.pdf"},
				{Md5: "44444444444444444444444444444444", PublicUrl: "https://example.com/four.pdf"},
			},
		},
	})

	documents, err := loadDocuments([]string{file1, file2}, false)
	if err != nil {
		t.Fatalf("loadDocuments() error = %v", err)
	}

	if got, want := len(documents), 5; got != want {
		t.Fatalf("loadDocuments() returned %d documents, want %d", got, want)
	}

	locations := make(map[string]int)
	for _, doc := range documents {
		key := documentLocationKey(doc)
		locations[key]++
	}

	for _, key := range []string{
		"filepath:bitsavers/one.pdf",
		"filepath:local/one.pdf",
		"url:https://example.com/two.pdf",
		"url:https://example.com/four.pdf",
		"",
	} {
		if got := locations[key]; got != 1 {
			t.Errorf("location %q occurs %d times, want 1", key, got)
		}
	}
}

func TestLoadDocumentsUnreadableFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.yaml")

	_, err := loadDocuments([]string{filename}, false)
	if err == nil {
		t.Fatal("loadDocuments() expected an error for an unreadable file")
	}
}

func TestLoadDocumentsInvalidYaml(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "invalid.yaml")

	if err := os.WriteFile(filename, []byte("invalid: [yaml"), 0600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := loadDocuments([]string{filename}, false)
	if err == nil {
		t.Fatal("loadDocuments() expected an error for invalid YAML")
	}
}
