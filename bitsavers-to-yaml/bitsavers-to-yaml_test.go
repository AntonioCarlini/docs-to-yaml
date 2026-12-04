package main

import (
	"bufio"
	"bytes"
	"docs-to-yaml/internal/document"
	"docs-to-yaml/internal/persistentstore"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// ----------------------------------------------------------------------
// Helper functions for creating temporary files and test data
// ----------------------------------------------------------------------

func createTempFile(t *testing.T, content string) string {
	t.Helper()
	tmpFile, err := os.CreateTemp("", "test-*.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer tmpFile.Close()
	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	return tmpFile.Name()
}

func createTestMD5Store(t *testing.T, entries map[string]string) *persistentstore.Store[string, string] {
	t.Helper()
	store := &persistentstore.Store[string, string]{Data: make(map[string]string)}
	for key, md5 := range entries {
		store.Data[key] = md5
	}
	return store
}

// ----------------------------------------------------------------------
// Tests for FindAcceptablePaths
// ----------------------------------------------------------------------

func TestFindAcceptablePaths(t *testing.T) {
	tests := []struct {
		name              string
		indexContent      string
		expectedPaths     []string
		expectedLinesRead int // not directly returned, but we can log; we'll just check paths
	}{
		{
			name: "valid prefixes and acceptable file types",
			indexContent: `2021-09-24 22:05:17 dec/documentation/hardware/example.pdf
2021-09-24 22:05:18 able/firmware/rom.bin
2021-09-24 22:05:19 dilog/manual.txt
2021-09-24 22:05:20 emulex/schema.jpg
2021-09-24 22:05:21 mentec/guide.html
2021-09-24 22:05:22 terak/disk.doc
2021-09-24 22:05:23 other/ignore.pdf
		`,
			expectedPaths: []string{
				"dec/documentation/hardware/example.pdf",
				"dilog/manual.txt",
				"mentec/guide.html",
				"terak/disk.doc",
			},
		},
		{
			name: "reject file types",
			indexContent: `2021-09-24 22:05:17 dec/file.bin
2021-09-24 22:05:17 dec/file.gz
2021-09-24 22:05:17 dec/file.hex
2021-09-24 22:05:17 dec/file.jpg
2021-09-24 22:05:17 dec/file.lbl
2021-09-24 22:05:17 dec/file.lst
2021-09-24 22:05:17 dec/file.mcr
2021-09-24 22:05:17 dec/file.p75
2021-09-24 22:05:17 dec/file.png
2021-09-24 22:05:17 dec/file.pt
2021-09-24 22:05:17 dec/file.tar
2021-09-24 22:05:17 dec/file.tif
2021-09-24 22:05:17 dec/file.tiff
2021-09-24 22:05:17 dec/file.zip
2021-09-24 22:05:17 dec/file.dat
2021-09-24 22:05:17 dec/file.sav
2021-09-24 22:05:17 dec/file.jp2
`,
			expectedPaths: []string{}, // none should be accepted
		},
		{
			name: "accept file types",
			indexContent: `2021-09-24 22:05:17 dec/file.html
2021-09-24 22:05:17 dec/file.pdf
2021-09-24 22:05:17 dec/file.txt
2021-09-24 22:05:17 dec/file.doc
2021-09-24 22:05:17 dec/file.ln03
`,
			expectedPaths: []string{
				"dec/file.html",
				"dec/file.pdf",
				"dec/file.txt",
				"dec/file.doc",
				"dec/file.ln03",
			},
		},
		{
			name: "unknown file type prints warning but is accepted",
			indexContent: `2021-09-24 22:05:17 dec/file.xyz
`,
			expectedPaths: []string{"dec/file.xyz"},
		},
		{
			name: "mixed prefixes and types",
			indexContent: `2021-09-24 22:05:17 dec/ok.pdf
2021-09-24 22:05:17 able/ok.pdf
2021-09-24 22:05:17 dilog/ok.pdf
2021-09-24 22:05:17 emulex/ok.pdf
2021-09-24 22:05:17 mentec/ok.pdf
2021-09-24 22:05:17 terak/ok.pdf
2021-09-24 22:05:17 dec/bad.jpg
2021-09-24 22:05:17 other/bad.pdf
`,
			expectedPaths: []string{
				"able/ok.pdf",
				"dec/ok.pdf",
				"dilog/ok.pdf",
				"emulex/ok.pdf",
				"mentec/ok.pdf",
				"terak/ok.pdf",
			},
		},
		{
			name: "lines with fewer than 3 fields should be ignored (but may still be scanned)",
			indexContent: `2021-09-24 22:05:17 dec/ok.pdf
bad line
2021-09-25 10:00:00 able/file.txt
`,
			expectedPaths: []string{
				"able/file.txt",
				"dec/ok.pdf",
			},
		},
		{
			name: "sorting",
			indexContent: `2021-09-24 22:05:17 dec/b.pdf
2021-09-24 22:05:17 dec/a.pdf
2021-09-24 22:05:17 dec/c.pdf
`,
			expectedPaths: []string{
				"dec/a.pdf",
				"dec/b.pdf",
				"dec/c.pdf",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpFile := createTempFile(t, tt.indexContent)
			defer os.Remove(tmpFile)

			paths := FindAcceptablePaths(tmpFile)
			if paths == nil {
				paths = []string{}
			}

			// Filter out nil or empty strings (should not happen) but just in case
			filtered := []string{}
			for _, p := range paths {
				if p != "" {
					filtered = append(filtered, p)
				}
			}

			// Sort expected (already sorted in test cases)
			sort.Strings(tt.expectedPaths)

			if !reflect.DeepEqual(filtered, tt.expectedPaths) {
				t.Errorf("FindAcceptablePaths() = %v, want %v", filtered, tt.expectedPaths)
			}
		})
	}
}

// ----------------------------------------------------------------------
// Tests for MakeDocumentsFromPaths
// ----------------------------------------------------------------------

func TestMakeDocumentsFromPaths(t *testing.T) {
	// Helper to create a simple document with expected fields.
	makeDoc := func(path, format, partNum, title, pubDate, md5 string) Document {
		return Document{
			Md5:        md5,
			PubDate:    pubDate,
			Collection: "bitsavers",
			Size:       0,
			PublicUrl:  bitsavers_prefix + path,
			Format:     format,
			PartNum:    partNum,
			Title:      title,
		}
	}

	// Helper to create an expected document group.
	makeGroup := func(docs ...Document) document.DocumentGroup {
		group, err := document.NewDocumentGroup(docs[0])
		if err != nil {
			t.Fatalf("failed to create expected document group: %v", err)
		}

		for _, doc := range docs[1:] {
			if err := group.Add(doc); err != nil {
				t.Fatalf("failed to add expected document to group: %v", err)
			}
		}

		return *group
	}

	tests := []struct {
		name               string
		md5Entries         map[string]string
		documentPaths      []string
		expectedGroupCount int
		expectedGroups     document.DocumentGroupsMap
	}{
		{
			name:               "basic parsing - part number and title",
			documentPaths:      []string{"dec/part123_title.pdf"},
			expectedGroupCount: 1,
			expectedGroups: document.DocumentGroupsMap{
				"PART: part123": makeGroup(
					makeDoc("dec/part123_title.pdf", "PDF", "part123", "title", "", ""),
				),
			},
		},
		{
			name:               "no part number",
			documentPaths:      []string{"dec/simple-document.pdf"},
			expectedGroupCount: 1,
			expectedGroups: document.DocumentGroupsMap{
				"TITLE: simple-document": makeGroup(
					makeDoc("dec/simple-document.pdf", "PDF", "", "simple-document", "", ""),
				),
			},
		},
		{
			name:               "extract date from title",
			documentPaths:      []string{"dec/part123_title_Dec91.pdf"},
			expectedGroupCount: 1,
			expectedGroups: document.DocumentGroupsMap{
				"PART: part123": makeGroup(
					makeDoc("dec/part123_title_Dec91.pdf", "PDF", "part123", "title", "1991-12", ""),
				),
			},
		},
		{
			name:               "date not recognized because month not valid",
			documentPaths:      []string{"dec/part123_title_Xxx91.pdf"},
			expectedGroupCount: 1,
			expectedGroups: document.DocumentGroupsMap{
				"PART: part123": makeGroup(
					makeDoc("dec/part123_title_Xxx91.pdf", "PDF", "part123", "title_Xxx91", "", ""),
				),
			},
		},
		{
			name:               "format derived from extension",
			documentPaths:      []string{"dec/part123_title.txt"},
			expectedGroupCount: 1,
			expectedGroups: document.DocumentGroupsMap{
				"PART: part123": makeGroup(
					makeDoc("dec/part123_title.txt", "TXT", "part123", "title", "", ""),
				),
			},
		},
		{
			name: "MD5 lookup success",
			md5Entries: map[string]string{
				bitsavers_prefix + "dec/known.pdf": "abcdef1234567890abcdef1234567890",
			},
			documentPaths:      []string{"dec/known.pdf"},
			expectedGroupCount: 1,
			expectedGroups: document.DocumentGroupsMap{
				"abcdef1234567890abcdef1234567890": makeGroup(
					makeDoc("dec/known.pdf", "PDF", "", "known", "", "abcdef1234567890abcdef1234567890"),
				),
			},
		},
		{
			name: "filter out excluded prefixes",
			documentPaths: []string{
				"dec/pdp11/microfiche/Diagnostic_Program_Listings/bad.pdf",
				"dec/vax/microfiche/vms-source-listings/bad.txt",
				"dec/good.pdf",
			},
			expectedGroupCount: 1,
			expectedGroups: document.DocumentGroupsMap{
				"TITLE: good": makeGroup(
					makeDoc("dec/good.pdf", "PDF", "", "good", "", ""),
				),
			},
		},
		{
			name: "matching MD5 groups retain both copies",
			md5Entries: map[string]string{
				bitsavers_prefix + "dec/dup1.pdf": "abcdef1234567890abcdef1234567890",
				bitsavers_prefix + "dec/dup2.pdf": "abcdef1234567890abcdef1234567890",
			},
			documentPaths: []string{
				"dec/dup1.pdf",
				"dec/dup2.pdf",
			},
			expectedGroupCount: 1,
			expectedGroups: document.DocumentGroupsMap{
				"abcdef1234567890abcdef1234567890": makeGroup(
					makeDoc("dec/dup1.pdf", "PDF", "", "dup1", "", "abcdef1234567890abcdef1234567890"),
					makeDoc("dec/dup2.pdf", "PDF", "", "dup2", "", "abcdef1234567890abcdef1234567890"),
				),
			},
		},
		{
			name: "same fallback part number creates separate groups",
			documentPaths: []string{
				"dec/part123_title1.pdf",
				"dec/part123_title2.pdf",
			},
			expectedGroupCount: 2,
			expectedGroups: document.DocumentGroupsMap{
				"PART: part123": makeGroup(
					makeDoc("dec/part123_title1.pdf", "PDF", "part123", "title1", "", ""),
				),
				"PART: part123 (2)": makeGroup(
					makeDoc("dec/part123_title2.pdf", "PDF", "part123", "title2", "", ""),
				),
			},
		},
		{
			name: "same fallback title creates separate groups",
			documentPaths: []string{
				"dec/sametitle.pdf",
				"dec/sametitle.pdf",
			},
			expectedGroupCount: 2,
			expectedGroups: document.DocumentGroupsMap{
				"TITLE: sametitle": makeGroup(
					makeDoc("dec/sametitle.pdf", "PDF", "", "sametitle", "", ""),
				),
				"TITLE: sametitle (2)": makeGroup(
					makeDoc("dec/sametitle.pdf", "PDF", "", "sametitle", "", ""),
				),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			md5Store := createTestMD5Store(t, tt.md5Entries)

			// Capture stdout to avoid cluttering test output.
			oldStdout := os.Stdout
			_, w, _ := os.Pipe()
			os.Stdout = w

			groups, err := MakeDocumentsFromPaths("", tt.documentPaths, md5Store, false)

			w.Close()
			os.Stdout = oldStdout

			if err != nil {
				t.Fatalf("MakeDocumentsFromPaths() returned an error: %v", err)
			}

			if len(groups) != tt.expectedGroupCount {
				t.Errorf("Group count = %d, want %d", len(groups), tt.expectedGroupCount)
			}

			for key, expectedGroup := range tt.expectedGroups {
				actualGroup, ok := groups[key]
				if !ok {
					t.Errorf("Expected group key %q not found", key)
					continue
				}

				if actualGroup.Md5 != expectedGroup.Md5 {
					t.Errorf("MD5 mismatch for group %q: got %q, want %q",
						key, actualGroup.Md5, expectedGroup.Md5)
				}

				if len(actualGroup.Documents) != len(expectedGroup.Documents) {
					t.Errorf("Document count for group %q = %d, want %d",
						key, len(actualGroup.Documents), len(expectedGroup.Documents))
					continue
				}

				for i, expectedDoc := range expectedGroup.Documents {
					actualDoc := actualGroup.Documents[i]

					if actualDoc.Md5 != expectedDoc.Md5 {
						t.Errorf("Document %d in group %q: MD5 = %q, want %q",
							i, key, actualDoc.Md5, expectedDoc.Md5)
					}
					if actualDoc.PubDate != expectedDoc.PubDate {
						t.Errorf("Document %d in group %q: PubDate = %q, want %q",
							i, key, actualDoc.PubDate, expectedDoc.PubDate)
					}
					if actualDoc.Collection != expectedDoc.Collection {
						t.Errorf("Document %d in group %q: Collection = %q, want %q",
							i, key, actualDoc.Collection, expectedDoc.Collection)
					}
					if actualDoc.PublicUrl != expectedDoc.PublicUrl {
						t.Errorf("Document %d in group %q: PublicUrl = %q, want %q",
							i, key, actualDoc.PublicUrl, expectedDoc.PublicUrl)
					}
					if actualDoc.Format != expectedDoc.Format {
						t.Errorf("Document %d in group %q: Format = %q, want %q",
							i, key, actualDoc.Format, expectedDoc.Format)
					}
					if actualDoc.PartNum != expectedDoc.PartNum {
						t.Errorf("Document %d in group %q: PartNum = %q, want %q",
							i, key, actualDoc.PartNum, expectedDoc.PartNum)
					}
					if actualDoc.Title != expectedDoc.Title {
						t.Errorf("Document %d in group %q: Title = %q, want %q",
							i, key, actualDoc.Title, expectedDoc.Title)
					}
				}
			}
		})
	}
}

// ----------------------------------------------------------------------
// Integration test: full pipeline from index file and MD5 file to YAML
// ----------------------------------------------------------------------

func TestIntegration(t *testing.T) {
	// Prepare a temporary directory for output.
	tmpDir, err := os.MkdirTemp("", "bitsavers-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	indexContent := `2021-09-24 22:05:17 dec/part123_title_Dec91.pdf
2021-09-24 22:05:18 able/rom.bin
2021-09-24 22:05:19 mentec/guide.html
2021-09-24 22:05:20 dec/pdp11/microfiche/Diagnostic_Program_Listings/bad.pdf
2021-09-24 22:05:21 dec/known_md5.pdf
2021-09-24 22:05:22 dec/dup1.pdf
2021-09-24 22:05:23 dec/dup2.pdf
`
	indexFile := createTempFile(t, indexContent)
	defer os.Remove(indexFile)

	knownMD5 := "abcdef1234567890abcdef1234567890"
	duplicateMD5 := "11111111111111111111111111111111"

	md5Content := knownMD5 + `  dec/known_md5.pdf
` + duplicateMD5 + `  dec/dup1.pdf
` + duplicateMD5 + `  dec/dup2.pdf
`
	md5File := createTempFile(t, md5Content)
	defer os.Remove(md5File)

	outputYAML := filepath.Join(tmpDir, "output.yaml")

	// Step 1: Find acceptable paths.
	paths := FindAcceptablePaths(indexFile)
	expectedPaths := []string{
		"dec/dup1.pdf",
		"dec/dup2.pdf",
		"dec/known_md5.pdf",
		"dec/part123_title_Dec91.pdf",
		"dec/pdp11/microfiche/Diagnostic_Program_Listings/bad.pdf",
		"mentec/guide.html",
	}
	if !reflect.DeepEqual(paths, expectedPaths) {
		t.Errorf("FindAcceptablePaths returned %v, want %v", paths, expectedPaths)
	}

	// Step 2: Load MD5 store.
	md5Store := &persistentstore.Store[string, string]{
		Data: make(map[string]string),
	}
	md5Data, err := os.ReadFile(md5File)
	if err != nil {
		t.Fatalf("failed to read md5 file: %v", err)
	}
	scanner := bufio.NewScanner(strings.NewReader(string(md5Data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			md5sum := fields[0]
			relPath := fields[1]
			fullURL := bitsavers_prefix + relPath
			md5Store.Data[fullURL] = md5sum
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("error scanning md5 data: %v", err)
	}

	// Step 3: Build document groups.
	groups, err := MakeDocumentsFromPaths("", paths, md5Store, false)
	if err != nil {
		t.Fatalf("MakeDocumentsFromPaths failed: %v", err)
	}

	expectedGroupCount := 4
	if len(groups) != expectedGroupCount {
		t.Errorf("Document group count = %d, want %d", len(groups), expectedGroupCount)
	}

	expectedDocumentCount := 5
	actualDocumentCount := 0
	for _, group := range groups {
		actualDocumentCount += len(group.Documents)
	}
	if actualDocumentCount != expectedDocumentCount {
		t.Errorf("Document count = %d, want %d", actualDocumentCount, expectedDocumentCount)
	}

	// Check that both documents with the same MD5 have been retained.
	duplicateGroup, ok := groups[duplicateMD5]
	if !ok {
		t.Fatalf("expected group with MD5 %q not found", duplicateMD5)
	}
	if len(duplicateGroup.Documents) != 2 {
		t.Errorf("Duplicate MD5 group contains %d documents, want 2",
			len(duplicateGroup.Documents))
	}

	// Check that the document without an MD5 has an empty MD5 field.
	partGroup, ok := groups["PART: part123"]
	if !ok {
		t.Fatal("expected fallback group PART: part123 not found")
	}
	if len(partGroup.Documents) != 1 {
		t.Fatalf("PART: part123 group contains %d documents, want 1",
			len(partGroup.Documents))
	}
	if partGroup.Documents[0].Md5 != "" {
		t.Errorf("Document MD5 = %q, want empty string", partGroup.Documents[0].Md5)
	}

	// Step 4: Write YAML.
	err = document.WriteDocumentGroupsToYaml(groups, outputYAML)
	if err != nil {
		t.Fatalf("WriteDocumentGroupsToYaml failed: %v", err)
	}

	// Step 5: Read back and verify content.
	yamlContent, err := os.ReadFile(outputYAML)
	if err != nil {
		t.Fatalf("failed to read output YAML: %v", err)
	}

	expectedYAMLSubstrings := []string{
		`md5: "` + duplicateMD5 + `"`,
		"md5: " + knownMD5,
		"title: title",
		"pubdate: 1991-12",
		"title: dup1",
		"title: dup2",
		"title: guide",
	}

	for _, substr := range expectedYAMLSubstrings {
		if !bytes.Contains(yamlContent, []byte(substr)) {
			t.Errorf("YAML output missing expected substring %q (content=[%s])",
				substr, yamlContent)
		}
	}
}

// ----------------------------------------------------------------------
// Test for contains helper
// ----------------------------------------------------------------------

func TestContains(t *testing.T) {
	tests := []struct {
		slice     []string
		candidate string
		expected  bool
	}{
		{[]string{"a", "b", "c"}, "b", true},
		{[]string{"a", "b", "c"}, "d", false},
		{[]string{}, "a", false},
	}

	for _, tt := range tests {
		result := contains(tt.slice, tt.candidate)
		if result != tt.expected {
			t.Errorf("contains(%v, %q) = %v, want %v", tt.slice, tt.candidate, result, tt.expected)
		}
	}
}

// ----------------------------------------------------------------------
// Test for CreateBitsaversDocument
// ----------------------------------------------------------------------

func TestCreateBitsaversDocument(t *testing.T) {
	path := "dec/test.pdf"
	doc := CreateBitsaversDocument(path)
	if doc.Md5 != "" {
		t.Errorf("Md5 should be empty, got %q", doc.Md5)
	}
	if doc.PubDate != "" {
		t.Errorf("PubDate should be empty, got %q", doc.PubDate)
	}
	if doc.Collection != "bitsavers" {
		t.Errorf("Collection = %q, want bitsavers", doc.Collection)
	}
	expectedURL := bitsavers_prefix + path
	if doc.PublicUrl != expectedURL {
		t.Errorf("PublicUrl = %q, want %q", doc.PublicUrl, expectedURL)
	}
}

func TestBuildBitsaversURL(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "ordinary path",
			path: "dec/manual.pdf",
			want: "http://bitsavers.org/pdf/dec/manual.pdf",
		},
		{
			name: "space in filename",
			path: "dec/a b.txt",
			want: "http://bitsavers.org/pdf/dec/a%20b.txt",
		},
		{
			name: "hash in filename",
			path: "dec/a#b.txt",
			want: "http://bitsavers.org/pdf/dec/a%23b.txt",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := buildBitsaversURL(test.path)
			if got != test.want {
				t.Errorf("buildBitsaversURL(%q) = %q, want %q",
					test.path, got, test.want)
			}
		})
	}
}

func TestFindAcceptablePathsPreservesSpaces(t *testing.T) {
	content := strings.Join([]string{
		"2016-11-27 18:28:46 dec/alpha/21064/21064-aa-RISC Microprocessor Preliminary Data Sheet-apr92.pdf",
		"2016-11-27 18:28:46 dec/alpha/21064/manual.pdf",
		"2016-11-27 18:28:46 dec/alpha/21064/archive.zip",
		"2016-11-27 18:28:46 other/vendor/manual.pdf",
	}, "\n")

	filename := filepath.Join(t.TempDir(), "IndexByDate.txt")

	if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temporary index: %v", err)
	}

	got := FindAcceptablePaths(filename)

	want := []string{
		"dec/alpha/21064/21064-aa-RISC Microprocessor Preliminary Data Sheet-apr92.pdf",
		"dec/alpha/21064/manual.pdf",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("FindAcceptablePaths() = %q, want %q", got, want)
	}
}
