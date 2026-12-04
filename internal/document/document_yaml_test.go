package document

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v2"
)

func TestDocumentsYamlRoundTrip(t *testing.T) {
	want := DocumentsMap{
		"md5-a": {
			Format:   "PDF",
			Size:     1234,
			Md5:      "md5-a",
			Title:    "Alpha",
			PartNum:  "EK-ABCDE-AA-001",
			Filepath: "alpha.pdf",
		},
		"md5-b": {
			Format:   "TXT",
			Size:     5678,
			Md5:      "md5-b",
			Title:    "Bravo",
			Filepath: "bravo.txt",
		},
	}

	filename := filepath.Join(t.TempDir(), "documents.yaml")

	if err := WriteDocumentsToYaml(want, filename); err != nil {
		t.Fatalf("WriteDocumentsToYaml() error = %v", err)
	}

	got, err := ReadDocumentsFromYaml(filename)
	if err != nil {
		t.Fatalf("ReadDocumentsFromYaml() error = %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip result = %#v, want %#v", got, want)
	}
}

func TestDocumentGroupsYamlRoundTrip(t *testing.T) {
	first := Document{
		Format:   "PDF",
		Size:     1234,
		Md5:      "0123456789abcdef0123456789abcdef",
		Title:    "Example manual",
		Filepath: "first/manual.pdf",
	}

	second := Document{
		Format:    "PDF",
		Size:      1234,
		Md5:       first.Md5,
		Title:     "Example manual",
		Filepath:  "second/manual.pdf",
		PublicUrl: "https://example.com/manual.pdf",
	}

	group, err := NewDocumentGroup(first)
	if err != nil {
		t.Fatalf("NewDocumentGroup() error = %v", err)
	}

	if err := group.Add(second); err != nil {
		t.Fatalf("DocumentGroup.Add() error = %v", err)
	}

	singleton, err := NewDocumentGroup(Document{
		Title:    "No checksum",
		Filepath: "no-checksum.pdf",
	})
	if err != nil {
		t.Fatalf("NewDocumentGroup() for singleton error = %v", err)
	}

	want := DocumentGroupsMap{
		first.Md5:            *group,
		"TITLE: No checksum": *singleton,
	}

	filename := filepath.Join(t.TempDir(), "groups.yaml")

	if err := WriteDocumentGroupsToYaml(want, filename); err != nil {
		t.Fatalf("WriteDocumentGroupsToYaml() error = %v", err)
	}

	got, err := ReadDocumentGroupsFromYaml(filename)
	if err != nil {
		t.Fatalf("ReadDocumentGroupsFromYaml() error = %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip result = %#v, want %#v", got, want)
	}
}

func TestWriteDocumentGroupsToYamlStructure(t *testing.T) {
	doc := Document{
		Md5:      "0123456789abcdef0123456789abcdef",
		Title:    "Example manual",
		Filepath: "manual.pdf",
	}

	group, err := NewDocumentGroup(doc)
	if err != nil {
		t.Fatalf("NewDocumentGroup() error = %v", err)
	}

	groups := DocumentGroupsMap{
		doc.Md5: *group,
	}

	filename := filepath.Join(t.TempDir(), "groups.yaml")

	if err := WriteDocumentGroupsToYaml(groups, filename); err != nil {
		t.Fatalf("WriteDocumentGroupsToYaml() error = %v", err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	var got map[string][]Document
	if err := yaml.Unmarshal(data, &got); err != nil {
		t.Fatalf("failed to unmarshal group YAML as map[string][]Document: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("got %d groups, want 1", len(got))
	}

	if len(got[doc.Md5]) != 1 {
		t.Fatalf("got %d documents in group, want 1", len(got[doc.Md5]))
	}

	if strings.Contains(string(data), "documents:") {
		t.Errorf("YAML contains DocumentGroup fields instead of a sequence of Documents:\n%s", data)
	}
}

func TestReadDocumentGroupsFromYamlRejectsInvalidGroup(t *testing.T) {
	tests := []struct {
		name      string
		documents []Document
	}{
		{
			name: "empty group",
		},
		{
			name: "mismatched MD5",
			documents: []Document{
				{Md5: "0123456789abcdef0123456789abcdef"},
				{Md5: "abcdef0123456789abcdef0123456789"},
			},
		},
		{
			name: "missing MD5 in multiple documents",
			documents: []Document{
				{Title: "First"},
				{Title: "Second"},
			},
		},
		{
			name: "invalid MD5",
			documents: []Document{
				{Md5: "not-an-md5"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := yaml.Marshal(map[string][]Document{
				"test-group": tt.documents,
			})
			if err != nil {
				t.Fatalf("failed to marshal test YAML: %v", err)
			}

			filename := filepath.Join(t.TempDir(), "groups.yaml")
			if err := os.WriteFile(filename, data, 0644); err != nil {
				t.Fatalf("failed to write test YAML: %v", err)
			}

			if _, err := ReadDocumentGroupsFromYaml(filename); err == nil {
				t.Fatal("ReadDocumentGroupsFromYaml() succeeded, want error")
			}
		})
	}
}

func TestWriteDocumentGroupsToYamlRejectsInconsistentGroup(t *testing.T) {
	doc := Document{
		Md5: "0123456789abcdef0123456789abcdef",
	}

	group, err := NewDocumentGroup(doc)
	if err != nil {
		t.Fatalf("NewDocumentGroup() error = %v", err)
	}

	// Deliberately alter the group's MD5 after construction.
	group.Md5 = "abcdef0123456789abcdef0123456789"

	groups := DocumentGroupsMap{
		"test-group": *group,
	}

	filename := filepath.Join(t.TempDir(), "groups.yaml")

	if err := WriteDocumentGroupsToYaml(groups, filename); err == nil {
		t.Fatal("WriteDocumentGroupsToYaml() succeeded, want error")
	}
}

func TestReadDocumentsFromYamlFileNotFound(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.yaml")

	if _, err := ReadDocumentsFromYaml(filename); err == nil {
		t.Fatal("ReadDocumentsFromYaml() succeeded, want error")
	}
}

func TestReadDocumentGroupsFromYamlFileNotFound(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.yaml")

	if _, err := ReadDocumentGroupsFromYaml(filename); err == nil {
		t.Fatal("ReadDocumentGroupsFromYaml() succeeded, want error")
	}
}

func TestWriteDocumentGroupsToYamlEmptyGroup(t *testing.T) {
	doc := Document{
		Md5:   "",
		Title: "Valid document",
	}

	validGroup, err := NewDocumentGroup(doc)
	if err != nil {
		t.Fatalf("failed to create valid group: %v", err)
	}

	groups := DocumentGroupsMap{
		"empty": {
			Md5:       "",
			Documents: []Document{},
		},
		"valid": *validGroup,
	}

	filename := filepath.Join(t.TempDir(), "empty.yaml")

	err = WriteDocumentGroupsToYaml(groups, filename)
	if err == nil {
		t.Fatal("expected an error for an empty document group")
	}

	if !strings.Contains(err.Error(), `document group "empty" contains no documents`) {
		t.Errorf("unexpected error: %v", err)
	}
}
