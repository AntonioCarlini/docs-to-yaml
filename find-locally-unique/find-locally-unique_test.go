package main

import (
	"docs-to-yaml/internal/document"
	"path/filepath"
	"testing"
)

func TestNormalisePartNumber(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "period separator",
			input:    "AA-ABCDE-XY.A01",
			expected: "AAABCDEXYA01",
		},
		{
			name:     "hyphen separator",
			input:    "AA-ABCDE-XY-A01",
			expected: "AAABCDEXYA01",
		},
		{
			name:     "space before separator",
			input:    "AA-ABCDE-XY .A01",
			expected: "AAABCDEXYA01",
		},
		{
			name:     "space and hyphen before suffix",
			input:    "AA-ABCDE-XY -A01",
			expected: "AAABCDEXYA01",
		},
		{
			name:     "lowercase",
			input:    "aa-abcde-xy.a01",
			expected: "AAABCDEXYA01",
		},
		{
			name:     "empty",
			input:    "",
			expected: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := normalisePartNumber(test.input)
			if actual != test.expected {
				t.Errorf("normalisePartNumber(%q) = %q, want %q",
					test.input, actual, test.expected)
			}
		})
	}
}

func TestNormaliseTitle(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "lowercase",
			input:    "technical manual",
			expected: "TECHNICAL MANUAL",
		},
		{
			name:     "mixed case",
			input:    "Technical Manual",
			expected: "TECHNICAL MANUAL",
		},
		{
			name:     "preserve punctuation",
			input:    "Technical Manual, Volume 1.",
			expected: "TECHNICAL MANUAL, VOLUME 1.",
		},
		{
			name:     "preserve whitespace",
			input:    "Technical  Manual",
			expected: "TECHNICAL  MANUAL",
		},
		{
			name:     "empty",
			input:    "",
			expected: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := normaliseTitle(test.input)
			if actual != test.expected {
				t.Errorf("normaliseTitle(%q) = %q, want %q",
					test.input, actual, test.expected)
			}
		})
	}
}

func TestFindMatch(t *testing.T) {
	tests := []struct {
		name       string
		local      Document
		remote     []Document
		strictness matchingStrictness
		want       matchReason
	}{
		{
			name:       "md5 mode matches identical MD5",
			local:      Document{Md5: "abc"},
			remote:     []Document{{Md5: "abc"}},
			strictness: matchingStrictnessMD5,
			want:       matchMD5,
		},
		{
			name:       "md5 mode ignores repository filepath",
			local:      Document{Md5: "abc", Filepath: "/archive/bitsavers/manual.pdf"},
			strictness: matchingStrictnessMD5,
			want:       matchNone,
		},
		{
			name:       "normal mode rejects repository filepath",
			local:      Document{Md5: "abc", Filepath: "/archive/bitsavers/manual.pdf"},
			strictness: matchingStrictnessNormal,
			want:       matchPath,
		},
		{
			name:       "normal mode matches identical MD5",
			local:      Document{Md5: "abc"},
			remote:     []Document{{Md5: "abc"}},
			strictness: matchingStrictnessNormal,
			want:       matchMD5,
		},
		{
			name:       "normal mode does not match part number",
			local:      Document{PartNum: "AA-ABCDE-XY.A01"},
			remote:     []Document{{PartNum: "AA-ABCDE-XY-A01"}},
			strictness: matchingStrictnessNormal,
			want:       matchNone,
		},
		{
			name: "loose mode requires matching part number and title",
			local: Document{
				PartNum: "AA-ABCDE-XY.A01",
				Title:   "Technical Manual",
			},
			remote: []Document{{
				PartNum: "AA-ABCDE-XY-A01",
				Title:   "technical manual",
			}},
			strictness: matchingStrictnessLoose,
			want:       matchPartNumberAndTitle,
		},
		{
			name: "loose mode does not match part number alone",
			local: Document{
				PartNum: "AA-ABCDE-XY.A01",
				Title:   "Technical Manual",
			},
			remote: []Document{{
				PartNum: "AA-ABCDE-XY-A01",
				Title:   "Different Manual",
			}},
			strictness: matchingStrictnessLoose,
			want:       matchNone,
		},
		{
			name: "loose mode does not match title alone",
			local: Document{
				PartNum: "AA-ABCDE-XY.A01",
				Title:   "Technical Manual",
			},
			remote: []Document{{
				PartNum: "BB-ABCDE-XY-A01",
				Title:   "technical manual",
			}},
			strictness: matchingStrictnessLoose,
			want:       matchNone,
		},
		{
			name:       "very-loose mode matches part number alone",
			local:      Document{PartNum: "AA-ABCDE-XY.A01"},
			remote:     []Document{{PartNum: "AA-ABCDE-XY-A01"}},
			strictness: matchingStrictnessVeryLoose,
			want:       matchPartNumber,
		},
		{
			name:       "very-loose mode matches title alone",
			local:      Document{Title: "Technical Manual"},
			remote:     []Document{{Title: "technical manual"}},
			strictness: matchingStrictnessVeryLoose,
			want:       matchTitle,
		},
		{
			name:       "empty part numbers do not match",
			local:      Document{Title: "Technical Manual"},
			remote:     []Document{{Title: "Different Manual"}},
			strictness: matchingStrictnessVeryLoose,
			want:       matchNone,
		},
		{
			name:       "empty titles do not match",
			local:      Document{PartNum: "AA-ABCDE-XY.A01"},
			remote:     []Document{{PartNum: "BB-ABCDE-XY-A01"}},
			strictness: matchingStrictnessVeryLoose,
			want:       matchNone,
		},
		{
			name: "generated title is still compared",
			local: Document{
				Title: "Technical Manual",
				Flags: "T",
			},
			remote:     []Document{{Title: "technical manual"}},
			strictness: matchingStrictnessVeryLoose,
			want:       matchTitle,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := findMatch(
				test.local,
				buildRemoteDocumentIndex(test.remote),
				test.strictness,
			)
			if got != test.want {
				t.Errorf("findMatch() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestReadDocumentsFromYamlFiles(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "documents.yaml")

	doc1 := Document{
		Md5:      "0123456789abcdef0123456789abcdef",
		Filepath: "file:///local/one.pdf",
	}
	doc2 := Document{
		Md5:      "0123456789abcdef0123456789abcdef",
		Filepath: "file:///remote/one.pdf",
	}
	doc3 := Document{
		Md5:      "abcdef0123456789abcdef0123456789",
		Filepath: "file:///local/two.pdf",
	}

	group1, err := document.NewDocumentGroup(doc1)
	if err != nil {
		t.Fatal(err)
	}
	if err := group1.Add(doc2); err != nil {
		t.Fatal(err)
	}

	group2, err := document.NewDocumentGroup(doc3)
	if err != nil {
		t.Fatal(err)
	}

	groups := document.DocumentGroupsMap{
		doc1.Md5: *group1,
		doc3.Md5: *group2,
	}

	if err := document.WriteDocumentGroupsToYaml(groups, filename); err != nil {
		t.Fatal(err)
	}

	documents, err := readDocumentsFromYamlFiles([]string{filename})
	if err != nil {
		t.Fatal(err)
	}

	if len(documents) != 3 {
		t.Fatalf("got %d documents, want 3", len(documents))
	}
}

func TestReadDocumentsFromYamlFilesMissingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.yaml")

	documents, err := readDocumentsFromYamlFiles([]string{filename})
	if err == nil {
		t.Fatal("expected an error for a missing file")
	}
	if documents != nil {
		t.Errorf("got documents %v, want nil", documents)
	}
}

func TestReadDocumentsFromYamlFilesEmptyList(t *testing.T) {
	documents, err := readDocumentsFromYamlFiles(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(documents) != 0 {
		t.Errorf("got %d documents, want 0", len(documents))
	}
}
