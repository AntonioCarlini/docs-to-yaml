package main

import (
	"docs-to-yaml/internal/persistentstore"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeOverrideTestFile(t *testing.T, contents string) string {
	t.Helper()

	filename := filepath.Join(t.TempDir(), "overrides.yaml")
	if err := os.WriteFile(filename, []byte(contents), 0600); err != nil {
		t.Fatalf("Failed to write test override file: %v", err)
	}
	return filename
}

func TestLoadVaxHavenOverrides(t *testing.T) {
	const testURL = "http://www.vaxhaven.com/images/test.pdf"

	filename := writeOverrideTestFile(t, `
"`+testURL+`":
  md5: "f7a696a594b3ca029b84897be4529cc3"
  filesize: 774116
  part_num: "PART-123"
  title: "Test document"
  url_verified: true
`)

	overrides, err := LoadVaxHavenOverrides(filename)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	override, exists := overrides[testURL]
	if !exists {
		t.Fatalf("Expected override for %q", testURL)
	}

	if override.Md5 != "f7a696a594b3ca029b84897be4529cc3" {
		t.Errorf("Unexpected MD5: %q", override.Md5)
	}
	if override.FileSize != 774116 {
		t.Errorf("Unexpected file size: %d", override.FileSize)
	}
	if override.PartNum != "PART-123" {
		t.Errorf("Unexpected part number: %q", override.PartNum)
	}
	if override.Title != "Test document" {
		t.Errorf("Unexpected title: %q", override.Title)
	}
	if !override.URLVerified {
		t.Error("Expected URLVerified to be true")
	}
	expectedFields := []string{
		"md5",
		"filesize",
		"part_num",
		"title",
		"url_verified",
	}

	for _, field := range expectedFields {
		if !override.Fields[field] {
			t.Errorf("Expected field %q to be recorded as present", field)
		}
	}

}

func TestLoadVaxHavenOverridesOptionalFields(t *testing.T) {
	const testURL = "http://www.vaxhaven.com/images/test.pdf"

	filename := writeOverrideTestFile(t, `"`+testURL+`": {}`)

	overrides, err := LoadVaxHavenOverrides(filename)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	override := overrides[testURL]
	if len(override.Fields) != 0 {
		t.Errorf("Expected no fields to be recorded as present, got %v", override.Fields)
	}
	if override.URLVerified {
		t.Error("Expected URLVerified to default to false")
	}
	if override.Md5 != "" || override.FileSize != 0 ||
		override.PartNum != "" || override.Title != "" {
		t.Errorf("Expected optional fields to have zero values: %+v", override)
	}

}

func TestLoadVaxHavenOverridesDuplicateURL(t *testing.T) {
	const testURL = "http://www.vaxhaven.com/images/test.pdf"

	filename := writeOverrideTestFile(t, `
"`+testURL+`":
  part_num: "PART-123"
"`+testURL+`":
  part_num: "PART-456"
`)

	_, err := LoadVaxHavenOverrides(filename)
	if err == nil || !strings.Contains(err.Error(), "duplicate URL") {
		t.Fatalf("Expected duplicate URL error, got: %v", err)
	}
}

func TestLoadVaxHavenOverridesInvalidData(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "Invalid URL",
			content: `"not-a-url": {}`,
		},
		{
			name: "Invalid MD5",
			content: `
"http://example.com/doc.pdf":
  md5: "not-an-md5"
`,
		},
		{
			name: "Negative file size",
			content: `
"http://example.com/doc.pdf":
  filesize: -1
`,
		},
		{
			name: "Unknown field",
			content: `
"http://example.com/doc.pdf":
  file_size: 123
`,
		},
		{
			name: "Duplicate field",
			content: `
"http://example.com/doc.pdf":
  title: "First title"
  title: "Second title"
`,
		},
		{
			name: "Invalid URL verified value",
			content: `
"http://example.com/doc.pdf":
  url_verified: not-a-boolean
`,
		},
		{
			name: "Invalid file size value",
			content: `
"http://example.com/doc.pdf":
  filesize: not-a-number
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := writeOverrideTestFile(t, tt.content)

			_, err := LoadVaxHavenOverrides(filename)
			if err == nil {
				t.Error("Expected validation error")
			}
		})
	}
}

func TestLoadVaxHavenOverridesEmptyFile(t *testing.T) {
	filename := writeOverrideTestFile(t, "")

	overrides, err := LoadVaxHavenOverrides(filename)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if len(overrides) != 0 {
		t.Errorf("Expected empty overrides, got %d entries", len(overrides))
	}
}

func TestLoadVaxHavenOverridesPartialFields(t *testing.T) {
	const testURL = "http://www.vaxhaven.com/images/test.pdf"

	filename := writeOverrideTestFile(t, `
"`+testURL+`":
  part_num: "PART-123"
  filesize: 0
`)

	overrides, err := LoadVaxHavenOverrides(filename)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	override := overrides[testURL]

	if !override.Fields["part_num"] {
		t.Error("Expected part_num to be recorded as present")
	}
	if !override.Fields["filesize"] {
		t.Error("Expected filesize to be recorded as present")
	}
	if override.Fields["md5"] || override.Fields["title"] ||
		override.Fields["url_verified"] {
		t.Errorf("Unexpected fields recorded as present: %v", override.Fields)
	}

	if override.FileSize != 0 {
		t.Errorf("Expected file size 0, got %d", override.FileSize)
	}
}

func TestResolveVaxHavenDocuments(t *testing.T) {
	const (
		url1 = "http://www.vaxhaven.com/images/doc1.pdf"
		url2 = "http://www.vaxhaven.com/images/doc2.pdf"
		url3 = "http://www.vaxhaven.com/images/doc3.pdf"
		url4 = "http://www.vaxhaven.com/images/doc4.pdf"
	)

	const (
		md5_1 = "f7a696a594b3ca029b84897be4529cc3"
		md5_2 = "a7a696a594b3ca029b84897be4529cc3"
	)

	tests := []struct {
		name                     string
		documents                VaxHavenDocumentsByURL
		overrides                VaxHavenOverrides
		md5Data                  map[string]string
		expectedURLs             int
		expectedWarnings         map[string]int
		check                    func(*testing.T, VaxHavenResolution)
		expectedOverridesApplied int
	}{
		{
			name: "No override",
			documents: VaxHavenDocumentsByURL{
				url1: {{PublicUrl: url1, PartNum: "PART-1", Title: "Document 1"}},
			},
			md5Data: map[string]string{
				url1: md5_1,
			},
			expectedURLs: 1,
			check: func(t *testing.T, result VaxHavenResolution) {
				doc := result.DocumentsByURL[url1][0]
				if doc.Md5 != md5_1 {
					t.Errorf("Expected cached MD5 %q, got %q", md5_1, doc.Md5)
				}
				if len(result.Warnings) != 0 {
					t.Errorf("Expected no warnings, got %v", result.Warnings)
				}
			},
		},
		{
			name: "Matching override",
			documents: VaxHavenDocumentsByURL{
				url1: {{PublicUrl: url1, PartNum: "PART-1", Title: "Document 1", Size: 774116}},
			},
			overrides: VaxHavenOverrides{
				url1: {
					Md5:      md5_1,
					FileSize: 774116,
					PartNum:  "PART-1",
					Title:    "Document 1",
					Fields: map[string]bool{
						"md5": true, "filesize": true,
						"part_num": true, "title": true,
					},
				},
			},
			expectedURLs:             1,
			expectedOverridesApplied: 1,
			check: func(t *testing.T, result VaxHavenResolution) {
				doc := result.DocumentsByURL[url1][0]
				if doc.Md5 != md5_1 {
					t.Errorf("Expected override MD5 %q, got %q", md5_1, doc.Md5)
				}
				if doc.Size != 774116 {
					t.Errorf("Expected file size 774116, got %d", doc.Size)
				}
				if len(result.Warnings) != 0 {
					t.Errorf("Expected no warnings, got %v", result.Warnings)
				}
			},
		},
		{
			name: "No matching metadata",
			documents: VaxHavenDocumentsByURL{
				url1: {{PublicUrl: url1, PartNum: "PART-1", Title: "Document 1"}},
			},
			overrides: VaxHavenOverrides{
				url1: {
					PartNum: "PART-2",
					Fields:  map[string]bool{"part_num": true},
				},
			},
			expectedURLs: 1,
			expectedWarnings: map[string]int{
				warningOverrideNoMatch: 1,
			},
			check: func(t *testing.T, result VaxHavenResolution) {
				doc := result.DocumentsByURL[url1][0]
				if doc.PartNum != "PART-1" {
					t.Errorf("Expected original part number, got %q", doc.PartNum)
				}
			},
		},
		{
			name: "Ambiguous metadata match",
			documents: VaxHavenDocumentsByURL{
				url1: {
					{PublicUrl: url1, PartNum: "PART-1", Title: "Document 1"},
					{PublicUrl: url1, PartNum: "PART-2", Title: "Document 2"},
				},
			},
			overrides: VaxHavenOverrides{
				url1: {
					Fields: map[string]bool{},
				},
			},
			expectedURLs: 1,
			expectedWarnings: map[string]int{
				warningOverrideAmbiguous:   1,
				warningURLMetadataConflict: 1,
			},
			check: func(t *testing.T, result VaxHavenResolution) {
				if len(result.DocumentsByURL[url1]) != 2 {
					t.Errorf("Expected both metadata records to be retained")
				}
			},
		},
		{
			name: "Conflicting records retained",
			documents: VaxHavenDocumentsByURL{
				url1: {
					{PublicUrl: url1, PartNum: "PART-1", Title: "Document 1"},
					{PublicUrl: url1, PartNum: "PART-2", Title: "Document 2"},
				},
			},
			expectedOverridesApplied: 0,
			expectedURLs:             1,
			expectedWarnings: map[string]int{
				warningURLMetadataConflict: 1,
			},
			check: func(t *testing.T, result VaxHavenResolution) {
				if len(result.DocumentsByURL[url1]) != 2 {
					t.Errorf("Expected both metadata records to be retained")
				}
			},
		},
		{
			name: "Unverified URL absent from index",
			overrides: VaxHavenOverrides{
				url2: {
					Md5:         md5_1,
					PartNum:     "PART-2",
					Title:       "Document 2",
					URLVerified: false,
					Fields: map[string]bool{
						"md5": true, "part_num": true, "title": true,
					},
				},
			},
			expectedOverridesApplied: 0,
			expectedURLs:             0,
			expectedWarnings: map[string]int{
				warningOverrideURLNotFound: 1,
			},
		},
		{
			name: "Verified URL absent from index",
			overrides: VaxHavenOverrides{
				url3: {
					Md5:         md5_2,
					FileSize:    123456,
					PartNum:     "PART-3",
					Title:       "Document 3",
					URLVerified: true,
					Fields: map[string]bool{
						"md5": true, "filesize": true,
						"part_num": true, "title": true,
						"url_verified": true,
					},
				},
			},
			expectedOverridesApplied: 1,
			expectedURLs:             1,
			check: func(t *testing.T, result VaxHavenResolution) {
				doc := result.DocumentsByURL[url3][0]
				if doc.Md5 != md5_2 {
					t.Errorf("Expected MD5 %q, got %q", md5_2, doc.Md5)
				}
				if doc.PartNum != "PART-3" || doc.Title != "Document 3" {
					t.Errorf("Unexpected document metadata: %+v", doc)
				}
				if doc.Size != 123456 {
					t.Errorf("Expected file size 123456, got %d", doc.Size)
				}
			},
		},
		{
			name: "Verified URL with incomplete override",
			overrides: VaxHavenOverrides{
				url4: {
					Md5:         md5_1,
					PartNum:     "PART-4",
					URLVerified: true,
					Fields: map[string]bool{
						"md5": true, "part_num": true,
						"url_verified": true,
					},
				},
			},
			expectedOverridesApplied: 0,
			expectedURLs:             0,
			expectedWarnings: map[string]int{
				warningOverrideIncomplete: 1,
			},
		},
		{
			name: "Cached MD5 takes precedence over override",
			documents: VaxHavenDocumentsByURL{
				url1: {{PublicUrl: url1, PartNum: "PART-1", Title: "Document 1"}},
			},
			overrides: VaxHavenOverrides{
				url1: {
					Md5:     md5_2,
					PartNum: "PART-1",
					Title:   "Document 1",
					Fields: map[string]bool{
						"md5": true, "part_num": true, "title": true,
					},
				},
			},
			md5Data: map[string]string{
				url1: md5_1,
			},
			expectedOverridesApplied: 1,
			expectedURLs:             1,
			check: func(t *testing.T, result VaxHavenResolution) {
				doc := result.DocumentsByURL[url1][0]
				if doc.Md5 != md5_1 {
					t.Errorf("Expected cached MD5 %q, got %q", md5_1, doc.Md5)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			md5Store := &persistentstore.Store[string, string]{
				Data: make(map[string]string),
			}
			for key, value := range tt.md5Data {
				md5Store.Data[key] = value
			}

			result := ResolveVaxHavenDocuments(
				tt.documents,
				tt.overrides,
				md5Store,
			)

			if len(result.DocumentsByURL) != tt.expectedURLs {
				t.Errorf("Expected %d URLs, got %d",
					tt.expectedURLs, len(result.DocumentsByURL))
			}

			warningCounts := make(map[string]int)
			for _, warning := range result.Warnings {
				warningCounts[warning.Code]++
			}
			if result.OverridesApplied != tt.expectedOverridesApplied {
				t.Errorf("OverridesApplied = %d, want %d",
					result.OverridesApplied, tt.expectedOverridesApplied)
			}

			for code, expected := range tt.expectedWarnings {
				if warningCounts[code] != expected {
					t.Errorf("Expected %d warnings with code %q, got %d",
						expected, code, warningCounts[code])
				}
			}

			if tt.check != nil {
				tt.check(t, result)
			}

			if md5Store.Dirty {
				t.Error("Expected MD5 store to remain unmodified")
			}
		})
	}
}

func TestSummariseVaxHavenResolution(t *testing.T) {
	resolution := VaxHavenResolution{
		DocumentsByURL: VaxHavenDocumentsByURL{
			"url1": {
				{PartNum: "AA-001", Title: "Document 1"},
				{PartNum: "AA-002", Title: "Document 2"},
			},
			"url2": {
				{PartNum: "AA-003", Title: "Document 3"},
			},
			"url3": {},
		},
		Warnings: []VaxHavenWarning{
			{URL: "url1", Code: warningURLMetadataConflict},
			{URL: "url1", Code: warningOverrideAmbiguous},
			{URL: "url2", Code: warningURLMetadataConflict},
			{URL: "url3", Code: warningOverrideURLNotFound},
		},
	}

	got := SummariseVaxHavenResolution(resolution)

	if got.URLCount != 3 {
		t.Errorf("URLCount = %d, want 3", got.URLCount)
	}

	if got.DocumentCount != 3 {
		t.Errorf("DocumentCount = %d, want 3", got.DocumentCount)
	}

	if got.WarningCount != 4 {
		t.Errorf("WarningCount = %d, want 4", got.WarningCount)
	}

	expectedWarnings := map[string]int{
		warningURLMetadataConflict: 2,
		warningOverrideAmbiguous:   1,
		warningOverrideURLNotFound: 1,
	}

	if !reflect.DeepEqual(got.WarningsByCode, expectedWarnings) {
		t.Errorf("WarningsByCode = %v, want %v",
			got.WarningsByCode, expectedWarnings)
	}
}
