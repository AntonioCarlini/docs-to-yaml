package main

import (
	"docs-to-yaml/internal/document"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuildVaxHavenDocumentGroupsAndWriteYaml(t *testing.T) {
	documentsByURL := VaxHavenDocumentsByURL{
		"http://example.com/shared.pdf": {
			{
				Md5:        "",
				PartNum:    "PART-1",
				Title:      "Document version 1",
				PublicUrl:  "http://example.com/shared.pdf",
				Collection: "VaxHaven",
			},
			{
				Md5:        "",
				PartNum:    "PART-2",
				Title:      "Document version 2",
				PublicUrl:  "http://example.com/shared.pdf",
				Collection: "VaxHaven",
			},
		},
		"http://example.com/copy.pdf": {
			{
				Md5:        "0123456789abcdef0123456789abcdef",
				PartNum:    "PART-3",
				Title:      "Document with a known copy",
				PublicUrl:  "http://example.com/copy.pdf",
				Collection: "VaxHaven",
			},
		},
		"http://example.com/original.pdf": {
			{
				Md5:        "0123456789abcdef0123456789abcdef",
				PartNum:    "PART-4",
				Title:      "Another copy of the same document",
				PublicUrl:  "http://example.com/original.pdf",
				Collection: "VaxHaven",
			},
		},
	}

	groups, err := BuildVaxHavenDocumentGroups(documentsByURL)
	if err != nil {
		t.Fatalf("BuildVaxHavenDocumentGroups failed: %v", err)
	}

	if len(groups) != 3 {
		t.Fatalf("Got %d groups, want 3", len(groups))
	}

	documentCount := 0
	for _, group := range groups {
		documentCount += len(group.Documents)
	}

	if documentCount != 4 {
		t.Fatalf("Got %d documents, want 4", documentCount)
	}

	md5Group, exists := groups["0123456789abcdef0123456789abcdef"]
	if !exists {
		t.Fatal("Expected MD5 group not found")
	}

	if len(md5Group.Documents) != 2 {
		t.Errorf("MD5 group contains %d documents, want 2",
			len(md5Group.Documents))
	}

	for _, key := range []string{"PART: PART-1", "PART: PART-2"} {
		group, exists := groups[key]
		if !exists {
			t.Errorf("Expected singleton group %q not found", key)
			continue
		}

		if len(group.Documents) != 1 {
			t.Errorf("Group %q contains %d documents, want 1",
				key, len(group.Documents))
		}
	}

	outputFile := filepath.Join(t.TempDir(), "vaxhaven.yaml")

	if err := document.WriteDocumentGroupsToYaml(groups, outputFile); err != nil {
		t.Fatalf("WriteDocumentGroupsToYaml failed: %v", err)
	}

	readGroups, err := document.ReadDocumentGroupsFromYaml(outputFile)
	if err != nil {
		t.Fatalf("ReadDocumentGroupsFromYaml failed: %v", err)
	}

	if !reflect.DeepEqual(groups, readGroups) {
		t.Errorf("YAML round trip changed document groups")
	}
}
