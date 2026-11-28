package indexcsv

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

//type Document = document.Document

func TestWriteDocumentsToCsv(t *testing.T) {
	documents := map[string]Document{
		"md5_1": {
			Title:      "Document 1",
			Filepath:   "document1.pdf",
			PublicUrl:  "https://example.com/document1.pdf",
			PubDate:    "2024-01-01",
			PartNum:    "12345",
			Md5:        "md5_1",
			Collection: "collection1",
		},
		"md5_2": {
			Title:      "Document 2",
			Filepath:   "document2.pdf",
			PublicUrl:  "https://example.com/document2.pdf",
			PubDate:    "2024-02-01",
			PartNum:    "67890",
			Md5:        "md5_2",
			Collection: "collection2",
		},
	}

	filePath := filepath.Join(t.TempDir(), "test.csv")

	err := WriteDocumentsToCsv(documents, filePath)
	if err != nil {
		t.Fatalf("WriteDocumentsToCsv() error = %v", err)
	}

	file, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("Failed to open CSV file: %v", err)
	}
	defer file.Close()

	csvReader := csv.NewReader(file)
	records, err := csvReader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to read CSV records: %v", err)
	}

	if len(records) != len(documents)+1 {
		t.Fatalf("Expected %d records, got %d", len(documents)+1, len(records))
	}

	if !reflect.DeepEqual(records[0], CsvHeadings()) {
		t.Errorf("CSV header = %v, want %v", records[0], CsvHeadings())
	}

	for _, record := range records[1:] {
		doc, ok := documents[record[6]]
		if !ok {
			t.Errorf("Unexpected MD5 checksum in CSV record: %s", record[6])
			continue
		}

		expectedRecord := ConvertDocumentToCsv(doc)

		if !reflect.DeepEqual(record, expectedRecord) {
			t.Errorf("CSV record = %v, want %v", record, expectedRecord)
		}
	}
}

func TestWriteDocumentsToCsvSingleDocument(t *testing.T) {
	documents := map[string]Document{
		"md5_1": {
			Title:      "Document 1",
			Filepath:   "document1.pdf",
			PublicUrl:  "https://example.com/document1.pdf",
			PubDate:    "2024-01-01",
			PartNum:    "12345",
			Md5:        "md5_1",
			Collection: "collection1",
		},
	}

	filePath := filepath.Join(t.TempDir(), "test.csv")

	err := WriteDocumentsToCsv(documents, filePath)
	if err != nil {
		t.Fatalf("WriteDocumentsToCsv() error = %v", err)
	}

	file, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("Failed to open CSV file: %v", err)
	}
	defer file.Close()

	csvReader := csv.NewReader(file)
	records, err := csvReader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to read CSV records: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("Expected 2 records, got %d", len(records))
	}

	if !reflect.DeepEqual(records[0], CsvHeadings()) {
		t.Errorf("CSV header = %v, want %v", records[0], CsvHeadings())
	}

	expectedRecord := ConvertDocumentToCsv(documents["md5_1"])

	if !reflect.DeepEqual(records[1], expectedRecord) {
		t.Errorf("CSV record = %v, want %v", records[1], expectedRecord)
	}
}

func TestWriteDocumentsToCsvEmptyMap(t *testing.T) {
	documents := map[string]Document{}

	filePath := filepath.Join(t.TempDir(), "test.csv")

	err := WriteDocumentsToCsv(documents, filePath)
	if err != nil {
		t.Fatalf("WriteDocumentsToCsv() error = %v", err)
	}

	file, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("Failed to open CSV file: %v", err)
	}
	defer file.Close()

	csvReader := csv.NewReader(file)
	records, err := csvReader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to read CSV records: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("Expected 1 record (header only), got %d", len(records))
	}

	if !reflect.DeepEqual(records[0], CsvHeadings()) {
		t.Errorf("CSV header = %v, want %v", records[0], CsvHeadings())
	}
}

func TestReadDocumentsFromCsv(t *testing.T) {
	// The index and the MD5 checksum must match for the test to work
	docsMap := map[string]Document{
		"abc": {Title: "Doc-1", Md5: "abc", Filepath: "doc-1.pdf", Format: "PDF"},
		"def": {Title: "Doc-2", Md5: "def", Filepath: "doc-2.txt", Format: "TXT"},
	}

	// Write out a CSV file that matches the data in docsMap
	// Create the CSV file
	tempFilename := HelperCreateTempFileName(0)
	csvFile, err := os.Create(tempFilename)

	if err != nil {
		t.Fatalf("FATAL: Cannot create CSV file for %s: %v", tempFilename, err)
	}
	defer csvFile.Close()

	// Start with the header
	csvFile.WriteString(fmt.Sprintf("%s\n", strings.Join(CsvHeadings(), ",")))
	// For each Document, build a
	for _, doc := range docsMap {
		// Note: this assumes that doc is simple enough that no special character handling will be needed.
		csvFile.WriteString(fmt.Sprintf("%s\n", strings.Join(ConvertDocumentToCsv(doc), ",")))
	}
	csvFile.Close()

	// Now read back the CSV file and verify the same data comes back
	loadedDocsMap, err := ReadDocumentsFromCsv(tempFilename)
	if err != nil {
		t.Fatalf("FATAL: Cannot load manually created CSV file %s: %v", tempFilename, err)
	}

	if len(docsMap) != len(loadedDocsMap) {
		t.Fatalf("FATAL: started with %d docs but loaded %d from CSV", len(docsMap), len(loadedDocsMap))
	}

	// Walk through original docs map, ensuring that each key exists in the loaded documents and each original oc matches the loaded document
	for key, _ := range docsMap {
		if _, present := loadedDocsMap[key]; !present {
			t.Fatalf("FATAL: original key %s not present in map of loaded docs", key)
		}
		if docsMap[key] != loadedDocsMap[key] {
			t.Fatalf("FATAL: with key %s original doc %v does not match loaded doc %v", key, docsMap[key], loadedDocsMap[key])
		}
	}

	// Now perform the same checks but this time starting with loaded docs and checking against the originals
	for key, _ := range loadedDocsMap {
		if _, present := docsMap[key]; !present {
			t.Fatalf("FATAL: loaded key %s not present in map of original docs", key)
		}
		if loadedDocsMap[key] != docsMap[key] {
			t.Fatalf("FATAL: with key %s loaded doc %v does not match original doc %v", key, loadedDocsMap[key], docsMap[key])
		}
	}

	// Delete the CSV file that was created
	err = os.Remove(tempFilename)
	if err != nil {
		t.Fatalf("FATAL: cannot delete CSV file %s", tempFilename)
	}
}

func HelperCreateTempFileName(index int) string {
	return fmt.Sprintf("mytempfile_%s_%d.txt", time.Now().Format("20060102_150405"), index)
}

func TestConvertDocumentToCsv(t *testing.T) {
	tests := []struct {
		name     string
		document Document
		expected  []string
	}{
		{
			name: "fully populated document",
			document: Document{
				Title:      "Document 1",
				Filepath:   "document1.pdf",
				PublicUrl:  "https://example.com/document1.pdf",
				PubDate:    "2024-01-01",
				PartNum:    "12345",
				Md5:        "md5_1",
				Collection: "collection1",
			},
			expected: []string{
				"Doc",
				"Document 1",
				"document1.pdf",
				"https://example.com/document1.pdf",
				"2024-01-01",
				"12345",
				"md5_1",
				"'collection=collection1'",
			},
		},
		{
			name:     "empty document",
			document: Document{},
			expected: []string{
				"Doc",
				"",
				"",
				"",
				"",
				"",
				"",
				"'collection='",
			},
		},
		{
			name: "special characters",
			document: Document{
				Title:      "Document, with comma",
				Filepath:   "path/to/document.pdf",
				PublicUrl:  "https://example.com/document.pdf",
				PubDate:    "2024-01-01",
				PartNum:    "Part \"12345\"",
				Md5:        "md5_3",
				Collection: "collection, with comma",
			},
			expected: []string{
				"Doc",
				"Document, with comma",
				"path/to/document.pdf",
				"https://example.com/document.pdf",
				"2024-01-01",
				"Part \"12345\"",
				"md5_3",
				"'collection=collection, with comma'",
			},
		},
		{
			name: "newline in title",
			document: Document{
				Title: "Document\nwith newline",
			},
			expected: []string{
				"Doc",
				"Document\nwith newline",
				"",
				"",
				"",
				"",
				"",
				"'collection='",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ConvertDocumentToCsv(tt.document)

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("ConvertDocumentToCsv() = %v, want %v", got, tt.expected)
			}
		})
	}
}
