package document

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v2"
)

func TestDetermineDocumentFormat(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		want     string
		wantErr  bool
	}{
		{name: "PDF", filename: "foo.pdf", want: "PDF"},
		{name: "lowercase extension", filename: "foo.txt", want: "TXT"},
		{name: "uppercase extension", filename: "foo.TXT", want: "TXT"},
		{name: "mixed case extension", filename: "foo.PdF", want: "PDF"},
		{name: "HTM alias", filename: "foo.htm", want: "HTML"},
		{name: "JPG alias", filename: "foo.jpg", want: "JPEG"},
		{name: "JP2 alias", filename: "foo.jp2", want: "JPEG"},
		{name: "ZIP", filename: "foo.zip", want: "ZIP"},
		{name: "DOC", filename: "foo.doc", want: "DOC"},
		{name: "unknown extension", filename: "foo.unknown", want: "???", wantErr: true},
		{name: "no extension", filename: "foo", want: "???", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DetermineDocumentFormat(tt.filename)

			if got != tt.want {
				t.Errorf("DetermineDocumentFormat(%q) = %q, want %q",
					tt.filename, got, tt.want)
			}

			if (err != nil) != tt.wantErr {
				t.Errorf("DetermineDocumentFormat(%q) error = %v, wantErr %t",
					tt.filename, err, tt.wantErr)
			}
		})
	}
}

func TestDetermineDocumentPropertiesFromPath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		format  string
		partNum string
		pubDate string
		title   string
	}{
		{
			name:    "invalid part number without date",
			path:    "/path/path/bad-part-num_Title_Text_No_Date.pdf",
			format:  "PDF",
			partNum: "",
			pubDate: "",
			title:   "bad-part-num Title Text No Date",
		},
		{
			name:    "valid part number without date",
			path:    "/path/path/EK-ABCDE-AA-001_Title_Text_No_Date.pdf",
			format:  "PDF",
			partNum: "EK-ABCDE-AA-001",
			pubDate: "",
			title:   "Title Text No Date",
		},
		{
			name:    "valid part number with month date",
			path:    "/path/path/EK-ABCDE-AA-001_Title_Text_Mar83.pdf",
			format:  "PDF",
			partNum: "EK-ABCDE-AA-001",
			pubDate: "1983-03",
			title:   "Title Text",
		},
		{
			name:    "no part number with month date",
			path:    "/path/path/Title_Text_Mar83.pdf",
			format:  "PDF",
			partNum: "",
			pubDate: "1983-03",
			title:   "Title Text",
		},
		{
			name:    "no part number and no date",
			path:    "/path/path/Title_Text.pdf",
			format:  "PDF",
			partNum: "",
			pubDate: "",
			title:   "Title Text",
		},
		{
			name:    "valid part number with year date",
			path:    "/path/path/EK-ABCDE-AA-001_Title_Text_1979.txt",
			format:  "TXT",
			partNum: "EK-ABCDE-AA-001",
			pubDate: "1979",
			title:   "Title Text",
		},
		{
			name:    "invalid date retained in title",
			path:    "/path/path/Title_Text_Foo91.pdf",
			format:  "PDF",
			partNum: "",
			pubDate: "",
			title:   "Title Text Foo91",
		},
		{
			name:    "HTML alias",
			path:    "/path/path/Title_Text.htm",
			format:  "HTML",
			partNum: "",
			pubDate: "",
			title:   "Title Text",
		},
		{
			name:    "filename without underscores",
			path:    "/path/path/Title.pdf",
			format:  "PDF",
			partNum: "",
			pubDate: "",
			title:   "Title",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetermineDocumentPropertiesFromPath(tt.path, false)

			if got.Format != tt.format {
				t.Errorf("Format = %q, want %q", got.Format, tt.format)
			}
			if got.PartNum != tt.partNum {
				t.Errorf("PartNum = %q, want %q", got.PartNum, tt.partNum)
			}
			if got.PubDate != tt.pubDate {
				t.Errorf("PubDate = %q, want %q", got.PubDate, tt.pubDate)
			}
			if got.Title != tt.title {
				t.Errorf("Title = %q, want %q", got.Title, tt.title)
			}
		})
	}
}

func TestBuildKeyFromDocument(t *testing.T) {
	tests := []struct {
		name string
		doc  Document
		want string
	}{
		{
			name: "MD5 takes precedence",
			doc: Document{
				Md5:      "MY-MD5",
				PartNum:  "MY-PART-NUM",
				Title:    "MY-TITLE",
				Filepath: "my-file.pdf",
			},
			want: "MY-MD5",
		},
		{
			name: "part number with extension",
			doc: Document{
				PartNum:  "MY-PART-NUM",
				Title:    "MY-TITLE",
				Filepath: "my-file.pdf",
			},
			want: "MY-PART-NUM.pdf",
		},
		{
			name: "title with extension",
			doc: Document{
				Title:    "MY-TITLE",
				Filepath: "my-file.txt",
			},
			want: "MY-TITLE.txt",
		},
		{
			name: "filepath fallback",
			doc: Document{
				Filepath: "my-file.zip",
			},
			want: "my-file.zip",
		},
		{
			name: "part number without extension",
			doc: Document{
				PartNum:  "MY-PART-NUM",
				Filepath: "my-file",
			},
			want: "MY-PART-NUM",
		},
		{
			name: "title without extension",
			doc: Document{
				Title:    "MY-TITLE",
				Filepath: "my-file",
			},
			want: "MY-TITLE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildKeyFromDocument(tt.doc)

			if got != tt.want {
				t.Errorf("BuildKeyFromDocument(%#v) = %q, want %q",
					tt.doc, got, tt.want)
			}
		})
	}
}

func TestValidateDecPartNumber(t *testing.T) {
	tests := []struct {
		name       string
		partNumber string
		want       bool
	}{
		// EK-style part numbers.
		{name: "EK dotted suffix", partNumber: "EK-70C0B-TM.002", want: true},
		{name: "EK hyphen suffix", partNumber: "EK-258AA-MG-003", want: true},
		{name: "EK alphabetic suffix", partNumber: "EK-AS800-RM.A01", want: true},
		{name: "EK without suffix", partNumber: "EK-AAAAA-AC", want: true},
		{name: "EK slash format", partNumber: "EK-11/70-IP-001", want: true},

		// DEC-style part numbers.
		{name: "DS format", partNumber: "DS-0013D-TE", want: true},
		{name: "AA format", partNumber: "AA-PCU9A-TE", want: true},
		{name: "EY format", partNumber: "EY-0016E-DA-0002", want: true},
		{name: "EY dotted suffix", partNumber: "EY-U657E-SG.0001", want: true},
		{name: "DEC-11 format", partNumber: "DEC-11-ORUGA-A-D", want: true},
		{name: "DEC-00 format", partNumber: "DEC-00-HRK05-C-D", want: true},
		{name: "DEC-8I format", partNumber: "DEC-8I-HR2A-D", want: true},

		// MAINDEC-style part numbers.
		{name: "MAINDEC format", partNumber: "MAINDEC-08-D3BB-D", want: true},

		// MP printset formats.
		{name: "MP format", partNumber: "MP02538", want: true},
		{name: "MP format with leading zero", partNumber: "MP01957", want: true},
		{name: "MP hyphen suffix", partNumber: "MP01968-01", want: true},
		{name: "MP hyphen suffix 2", partNumber: "MP02068-01", want: true},
		{name: "MP with separator", partNumber: "MP-0TU56-00", want: true},

		// K-MN format.
		{name: "K-MN dotted suffix", partNumber: "K-MN-AS8X00-00-JG00.A06", want: true},

		// Invalid part numbers.
		{name: "too many characters", partNumber: "AAA-BBBBBBBB", want: false},
		{name: "empty string", partNumber: "", want: false},
		{name: "invalid EK format", partNumber: "EK-70C0B-T", want: false},
		{name: "invalid DEC format", partNumber: "DEC-11-ORUGA", want: false},
		{name: "invalid MAINDEC format", partNumber: "MAINDEC-08-D3BB", want: false},
		{name: "invalid MP format", partNumber: "MP1234", want: false},
		{name: "invalid K-MN format", partNumber: "K-MN-AS800-00", want: false},

		// The implementation uppercases before validation.
		{name: "lowercase", partNumber: "ek-70c0b-tm.002", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateDecPartNumber(tt.partNumber)

			if got != tt.want {
				t.Errorf("ValidateDecPartNumber(%q) = %t, want %t",
					tt.partNumber, got, tt.want)
			}
		})
	}
}

func TestValidateDate(t *testing.T) {
	tests := []struct {
		name string
		date string
		want string
	}{
		// YYYY format.
		{name: "minimum year", date: "1960", want: "1960"},
		{name: "maximum year", date: "2023", want: "2023"},
		{name: "valid year", date: "1979", want: "1979"},
		{name: "year below range", date: "1959", want: ""},
		{name: "year above range", date: "2024", want: ""},
		{name: "non numeric year", date: "ABCD", want: ""},

		// YYYYMM format.
		{name: "January", date: "197901", want: "1979-01"},
		{name: "September", date: "197909", want: "1979-09"},
		{name: "October", date: "197910", want: "1979-10"},
		{name: "December", date: "197912", want: "1979-12"},
		{name: "month zero", date: "197900", want: ""},
		{name: "month thirteen", date: "197913", want: ""},
		{name: "invalid year in YYYYMM", date: "202400", want: ""},
		{name: "non numeric YYYYMM", date: "ABCD01", want: ""},

		// mmmYY format.
		{name: "May 1991", date: "May91", want: "1991-05"},
		{name: "June 2000", date: "Jun00", want: "2000-06"},
		{name: "December 2024", date: "Dec24", want: "2024-12"},
		{name: "January 1925", date: "Jan25", want: "1925-01"},
		{name: "January 1926", date: "Jan26", want: "1926-01"},
		{name: "invalid month", date: "Foo91", want: ""},
		{name: "non numeric mmmYY year", date: "MayXX", want: ""},
		{name: "short input", date: "May", want: ""},
		{name: "empty input", date: "", want: ""},
		{name: "unsupported length", date: "May1991", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateDate(tt.date)

			if got != tt.want {
				t.Errorf("ValidateDate(%q) = %q, want %q",
					tt.date, got, tt.want)
			}
		})
	}
}

func TestSetFlags(t *testing.T) {
	tests := []struct {
		name     string
		initial  string
		flags    string
		expected string
	}{
		{
			name:     "empty flags",
			initial:  "",
			flags:    "",
			expected: "",
		},
		{
			name:     "unrecognised flag",
			initial:  "",
			flags:    "?",
			expected: "",
		},
		{
			name:     "set single flag",
			initial:  "",
			flags:    "T",
			expected: "T",
		},
		{
			name:     "set existing flag",
			initial:  "T",
			flags:    "T",
			expected: "T",
		},
		{
			name:     "set additional flag",
			initial:  "T",
			flags:    "P",
			expected: "TP",
		},
		{
			name:     "set multiple flags",
			initial:  "",
			flags:    "PTD",
			expected: "PTD",
		},
		{
			name:     "set mixed valid and invalid flags",
			initial:  "",
			flags:    "P?TD!",
			expected: "PTD",
		},
		{
			name:     "existing and new flags",
			initial:  "PT",
			flags:    "TD",
			expected: "PTD",
		},
		{
			name:     "duplicate flags in input",
			initial:  "",
			flags:    "PPTTDD",
			expected: "PTD",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := Document{
				Flags: tt.initial,
			}

			SetFlags(&doc, tt.flags)

			if doc.Flags != tt.expected {
				t.Errorf("SetFlags() = %q, want %q", doc.Flags, tt.expected)
			}
		})
	}
}

func TestClearFlags(t *testing.T) {
	tests := []struct {
		name     string
		initial  string
		flags    string
		expected string
	}{
		{
			name:     "empty flags",
			initial:  "",
			flags:    "",
			expected: "",
		},
		{
			name:     "unrecognised flag",
			initial:  "PTD",
			flags:    "?",
			expected: "PTD",
		},
		{
			name:     "clear single flag",
			initial:  "PTD",
			flags:    "T",
			expected: "PD",
		},
		{
			name:     "clear absent flag",
			initial:  "PD",
			flags:    "T",
			expected: "PD",
		},
		{
			name:     "clear multiple flags",
			initial:  "PTD",
			flags:    "PD",
			expected: "T",
		},
		{
			name:     "clear all flags",
			initial:  "PTD",
			flags:    "PTD",
			expected: "",
		},
		{
			name:     "clear mixed valid and invalid flags",
			initial:  "PTD",
			flags:    "P?D!",
			expected: "T",
		},
		{
			name:     "clear duplicate flags",
			initial:  "PPTTDD",
			flags:    "PTD",
			expected: "",
		},
		{
			name:     "clear empty input",
			initial:  "PTD",
			flags:    "",
			expected: "PTD",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := Document{
				Flags: tt.initial,
			}

			ClearFlags(&doc, tt.flags)

			if doc.Flags != tt.expected {
				t.Errorf("ClearFlags() = %q, want %q", doc.Flags, tt.expected)
			}
		})
	}
}

func TestComparisonString(t *testing.T) {
	tests := []struct {
		name     string
		doc      Document
		expected string
	}{
		{
			name: "all fields",
			doc: Document{
				Collection: "collection",
				Title:      "title",
				PartNum:    "partnum",
				Size:       1234,
				Filepath:   "filepath",
			},
			expected: "collectiontitlepartnum1234filepath",
		},
		{
			name:     "empty fields",
			doc:      Document{},
			expected: "0",
		},
		{
			name: "collection only",
			doc: Document{
				Collection: "collection",
			},
			expected: "collection0",
		},
		{
			name: "title only",
			doc: Document{
				Title: "title",
			},
			expected: "title0",
		},
		{
			name: "part number only",
			doc: Document{
				PartNum: "partnum",
			},
			expected: "partnum0",
		},
		{
			name: "size only",
			doc: Document{
				Size: 1234,
			},
			expected: "1234",
		},
		{
			name: "filepath only",
			doc: Document{
				Filepath: "filepath",
			},
			expected: "0filepath",
		},
		{
			name: "zero size",
			doc: Document{
				Collection: "collection",
				Size:       0,
			},
			expected: "collection0",
		},
		{
			name: "large size",
			doc: Document{
				Size: 987654321,
			},
			expected: "987654321",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComparisonString(tt.doc)

			if got != tt.expected {
				t.Errorf("ComparisonString() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestWriteDocumentsMapToOrderedYaml(t *testing.T) {
	tests := []struct {
		name         string
		documentsMap map[string]Document
		expectedKeys []string
	}{
		{
			name: "documents ordered by comparison string",
			documentsMap: map[string]Document{
				"key-z": {
					Title:    "Zulu",
					Filepath: "zulu.pdf",
					Format:   "PDF",
				},
				"key-a": {
					Title:    "Alpha",
					Filepath: "alpha.pdf",
					Format:   "PDF",
				},
				"key-m": {
					Title:    "Mike",
					Filepath: "mike.pdf",
					Format:   "PDF",
				},
			},
			expectedKeys: []string{"key-a", "key-m", "key-z"},
		},
		{
			name: "single document",
			documentsMap: map[string]Document{
				"key-single": {
					Title:    "Single",
					Filepath: "single.pdf",
					Format:   "PDF",
				},
			},
			expectedKeys: []string{"key-single"},
		},
		{
			name:         "empty map",
			documentsMap: map[string]Document{},
			expectedKeys: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputFilename := filepath.Join(t.TempDir(), "output.yaml")

			err := WriteDocumentsMapToOrderedYaml(
				tt.documentsMap,
				outputFilename,
			)
			if err != nil {
				t.Fatalf("WriteDocumentsMapToOrderedYaml() error = %v", err)
			}

			data, err := os.ReadFile(outputFilename)
			if err != nil {
				t.Fatalf("failed to read output file: %v", err)
			}

			// Check the order of keys in the output.
			lastIndex := -1
			for _, key := range tt.expectedKeys {
				index := strings.Index(string(data), key+":")
				if index == -1 {
					t.Fatalf("key %q not found in output", key)
				}
				if index <= lastIndex {
					t.Errorf("key %q appears out of order", key)
				}
				lastIndex = index
			}

			// Check that the YAML can be unmarshalled and contains
			// the expected documents.
			var got map[string]Document
			if err := yaml.Unmarshal(data, &got); err != nil {
				t.Fatalf("failed to unmarshal output YAML: %v", err)
			}

			if len(got) != len(tt.documentsMap) {
				t.Fatalf("got %d documents, want %d",
					len(got), len(tt.documentsMap))
			}

			for key, want := range tt.documentsMap {
				gotDoc, ok := got[key]
				if !ok {
					t.Errorf("document key %q missing from output", key)
					continue
				}

				if gotDoc != want {
					t.Errorf("document %q = %+v, want %+v",
						key, gotDoc, want)
				}
			}
		})
	}
}
