package indexcsv

import (
        "docs-to-yaml/internal/document"
        "encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"testing"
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
	expectedDocuments := map[string]Document{
		"md5_1": {
			Title:      "Document 1",
			Filepath:   "document1.pdf",
			PublicUrl:  "https://example.com/document1.pdf",
			PubDate:    "2024-01-01",
			PartNum:    "12345",
			Md5:        "md5_1",
			Format:     "PDF",
		},
		"md5_2": {
			Title:      "Document 2",
			Filepath:   "document2.pdf",
			PublicUrl:  "https://example.com/document2.pdf",
			PubDate:    "2024-02-01",
			PartNum:    "67890",
			Md5:        "md5_2",
			Format:     "PDF",
		},
	}

	filePath := filepath.Join(t.TempDir(), "test.csv")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("Failed to create CSV file: %v", err)
	}

	csvWriter := csv.NewWriter(file)

	if err := csvWriter.Write(CsvHeadings()); err != nil {
		t.Fatalf("Failed to write CSV header: %v", err)
	}

	for _, doc := range expectedDocuments {
		if err := csvWriter.Write(ConvertDocumentToCsv(doc)); err != nil {
			t.Fatalf("Failed to write CSV record: %v", err)
		}
	}

	csvWriter.Flush()

	if err := csvWriter.Error(); err != nil {
		t.Fatalf("Failed to flush CSV writer: %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Failed to close CSV file: %v", err)
	}

	gotDocuments, err := ReadDocumentsFromCsv(filePath)
	if err != nil {
		t.Fatalf("ReadDocumentsFromCsv() error = %v", err)
	}

	if len(gotDocuments) != len(expectedDocuments) {
		t.Fatalf("Expected %d documents, got %d", len(expectedDocuments), len(gotDocuments))
	}

	if !reflect.DeepEqual(gotDocuments, expectedDocuments) {
		t.Errorf("ReadDocumentsFromCsv() = %v, want %v", gotDocuments, expectedDocuments)
	}
}

func TestReadDocumentsFromCsvSingleDocument(t *testing.T) {
	expectedDocuments := map[string]Document{
		"md5_1": {
			Title:     "Document 1",
			Filepath:  "document1.pdf",
			PublicUrl: "https://example.com/document1.pdf",
			PubDate:   "2024-01-01",
			PartNum:   "12345",
			Md5:       "md5_1",
			Format:    "PDF",
                        Collection: "collection1",
		},
	}

	filePath := filepath.Join(t.TempDir(), "test.csv")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("Failed to create CSV file: %v", err)
	}

	csvWriter := csv.NewWriter(file)

	if err := csvWriter.Write(CsvHeadings()); err != nil {
		t.Fatalf("Failed to write CSV header: %v", err)
	}

	record := []string{
		"Doc",
		"Document 1",
		"document1.pdf",
		"https://example.com/document1.pdf",
		"2024-01-01",
		"12345",
		"md5_1",
		"'collection=collection1'",
	}

	if err := csvWriter.Write(record); err != nil {
		t.Fatalf("Failed to write CSV record: %v", err)
	}

	csvWriter.Flush()

	if err := csvWriter.Error(); err != nil {
		t.Fatalf("Failed to flush CSV writer: %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Failed to close CSV file: %v", err)
	}

	gotDocuments, err := ReadDocumentsFromCsv(filePath)
	if err != nil {
		t.Fatalf("ReadDocumentsFromCsv() error = %v", err)
	}

	if len(gotDocuments) != len(expectedDocuments) {
		t.Fatalf("Expected %d documents, got %d", len(expectedDocuments), len(gotDocuments))
	}

	if !reflect.DeepEqual(gotDocuments, expectedDocuments) {
		t.Errorf("ReadDocumentsFromCsv() = %v, want %v", gotDocuments, expectedDocuments)
	}
}

func TestReadDocumentsFromCsvHeaderOnly(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "test.csv")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("Failed to create CSV file: %v", err)
	}

	csvWriter := csv.NewWriter(file)

	if err := csvWriter.Write(CsvHeadings()); err != nil {
		t.Fatalf("Failed to write CSV header: %v", err)
	}

	csvWriter.Flush()

	if err := csvWriter.Error(); err != nil {
		t.Fatalf("Failed to flush CSV writer: %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Failed to close CSV file: %v", err)
	}

	gotDocuments, err := ReadDocumentsFromCsv(filePath)
	if err != nil {
		t.Fatalf("ReadDocumentsFromCsv() error = %v", err)
	}

	expectedDocuments := map[string]Document{}

	if !reflect.DeepEqual(gotDocuments, expectedDocuments) {
		t.Errorf("ReadDocumentsFromCsv() = %v, want %v", gotDocuments, expectedDocuments)
	}
}

func TestReadDocumentsFromCsvEmptyFile(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "test.csv")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("Failed to create CSV file: %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Failed to close CSV file: %v", err)
	}

	gotDocuments, err := ReadDocumentsFromCsv(filePath)
	if err != nil {
		t.Fatalf("ReadDocumentsFromCsv() error = %v", err)
	}

	expectedDocuments := map[string]Document{}

	if !reflect.DeepEqual(gotDocuments, expectedDocuments) {
		t.Errorf("ReadDocumentsFromCsv() = %v, want %v", gotDocuments, expectedDocuments)
	}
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


func TestReadDocumentsFromCsvIgnoresNonDocRecords(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "test.csv")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("Failed to create CSV file: %v", err)
	}

	csvWriter := csv.NewWriter(file)

	if err := csvWriter.Write(CsvHeadings()); err != nil {
		t.Fatalf("Failed to write CSV header: %v", err)
	}

	records := [][]string{
		{
			"Collection",
			"Collection 1",
			"",
			"",
			"",
			"",
			"",
			"",
		},
		{
			"Other",
			"Some other record",
			"",
			"",
			"",
			"",
			"",
			"",
		},
		{
			"Doc",
			"Document 1",
			"document1.pdf",
			"https://example.com/document1.pdf",
			"2024-01-01",
			"12345",
			"md5_1",
			"'collection=collection1'",
		},
	}

	for _, record := range records {
		if err := csvWriter.Write(record); err != nil {
			t.Fatalf("Failed to write CSV record: %v", err)
		}
	}

	csvWriter.Flush()

	if err := csvWriter.Error(); err != nil {
		t.Fatalf("Failed to flush CSV writer: %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Failed to close CSV file: %v", err)
	}

	expectedDocuments := map[string]Document{
		"md5_1": {
			Title:     "Document 1",
			Filepath:  "document1.pdf",
			PublicUrl: "https://example.com/document1.pdf",
			PubDate:   "2024-01-01",
			PartNum:   "12345",
			Md5:       "md5_1",
			Format:    "PDF",
                        Collection: "collection1",
		},
	}

	gotDocuments, err := ReadDocumentsFromCsv(filePath)
	if err != nil {
		t.Fatalf("ReadDocumentsFromCsv() error = %v", err)
	}

	if !reflect.DeepEqual(gotDocuments, expectedDocuments) {
		t.Errorf("ReadDocumentsFromCsv() = %v, want %v", gotDocuments, expectedDocuments)
	}
}

func TestReadDocumentsFromCsvSpecialCharacters(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "test.csv")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("Failed to create CSV file: %v", err)
	}

	csvWriter := csv.NewWriter(file)

	if err := csvWriter.Write(CsvHeadings()); err != nil {
		t.Fatalf("Failed to write CSV header: %v", err)
	}

	record := []string{
		"Doc",
		"Document, with comma and \"quotes\"\nand newline",
		"document1.pdf",
		"https://example.com/document1.pdf",
		"2024-01-01",
		"Part, \"12345\"",
		"md5_1",
		"'collection=collection1'",
	}

	if err := csvWriter.Write(record); err != nil {
		t.Fatalf("Failed to write CSV record: %v", err)
	}

	csvWriter.Flush()

	if err := csvWriter.Error(); err != nil {
		t.Fatalf("Failed to flush CSV writer: %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Failed to close CSV file: %v", err)
	}

	expectedDocuments := map[string]Document{
		"md5_1": {
			Title:     "Document, with comma and \"quotes\"\nand newline",
			Filepath:  "document1.pdf",
			PublicUrl: "https://example.com/document1.pdf",
			PubDate:   "2024-01-01",
			PartNum:   "Part, \"12345\"",
			Md5:       "md5_1",
			Format:    "PDF",
                        Collection: "collection1",
		},
	}

	gotDocuments, err := ReadDocumentsFromCsv(filePath)
	if err != nil {
		t.Fatalf("ReadDocumentsFromCsv() error = %v", err)
	}

	if !reflect.DeepEqual(gotDocuments, expectedDocuments) {
		t.Errorf("ReadDocumentsFromCsv() = %v, want %v", gotDocuments, expectedDocuments)
	}
}

func TestReadDocumentsFromCsvMissingFile(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "missing.csv")

	gotDocuments, err := ReadDocumentsFromCsv(filePath)

	if err == nil {
		t.Fatal("ReadDocumentsFromCsv() expected error for missing file")
	}

	if len(gotDocuments) != 0 {
		t.Errorf("ReadDocumentsFromCsv() = %v, want empty map", gotDocuments)
	}
}

func TestReadDocumentsFromCsvShortRecord(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "test.csv")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("Failed to create CSV file: %v", err)
	}

	csvWriter := csv.NewWriter(file)

	if err := csvWriter.Write(CsvHeadings()); err != nil {
		t.Fatalf("Failed to write CSV header: %v", err)
	}

	record := []string{
		"Doc",
		"Document 1",
	}

	if err := csvWriter.Write(record); err != nil {
		t.Fatalf("Failed to write CSV record: %v", err)
	}

	csvWriter.Flush()

	if err := csvWriter.Error(); err != nil {
		t.Fatalf("Failed to flush CSV writer: %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Failed to close CSV file: %v", err)
	}

	gotDocuments, err := ReadDocumentsFromCsv(filePath)

	if err == nil {
		t.Fatal("ReadDocumentsFromCsv() expected error for short record")
	}

	if len(gotDocuments) != 0 {
		t.Errorf("ReadDocumentsFromCsv() = %v, want empty map", gotDocuments)
	}
}

func TestReadDocumentsFromCsvInvalidFormat(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "test.csv")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("failed to create CSV file: %v", err)
	}

	writer := csv.NewWriter(file)

	if err := writer.Write(CsvHeadings()); err != nil {
		t.Fatalf("failed to write CSV header: %v", err)
	}

	record := []string{
		"Doc",
		"Document 1",
		"document.xyz",
		"",
		"",
		"",
		"",
		"",
	}

	if err := writer.Write(record); err != nil {
		t.Fatalf("failed to write CSV record: %v", err)
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		t.Fatalf("failed to flush CSV writer: %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("failed to close CSV file: %v", err)
	}

	gotDocuments, err := ReadDocumentsFromCsv(filePath)

	if err == nil {
		t.Fatal("ReadDocumentsFromCsv() expected error for invalid document format")
	}

	if len(gotDocuments) != 0 {
		t.Errorf("ReadDocumentsFromCsv() = %v, want empty map", gotDocuments)
	}
}

func TestReadDocumentsFromCsvCollection(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "test.csv")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("failed to create CSV file: %v", err)
	}

	writer := csv.NewWriter(file)

	if err := writer.Write(CsvHeadings()); err != nil {
		t.Fatalf("failed to write CSV header: %v", err)
	}

	record := []string{
		"Doc",
		"Document 1",
		"document.pdf",
		"",
		"",
		"",
		"",
                "'collection=TestCollection'",
	}


	if err := writer.Write(record); err != nil {
		t.Fatalf("failed to write CSV record: %v", err)
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		t.Fatalf("failed to flush CSV writer: %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("failed to close CSV file: %v", err)
	}

	gotDocuments, err := ReadDocumentsFromCsv(filePath)
	if err != nil {
		t.Fatalf("ReadDocumentsFromCsv() unexpected error: %v", err)
	}

	wantDocument := Document{
		Title:      "Document 1",
		Filepath:   "document.pdf",
		Format:     "PDF",
		Collection: "TestCollection",
	}

	wantDocuments := map[string]Document{
		document.BuildKeyFromDocument(wantDocument): wantDocument,
	}

	if !reflect.DeepEqual(gotDocuments, wantDocuments) {
		t.Errorf("ReadDocumentsFromCsv() = %v, want %v", gotDocuments, wantDocuments)
	}
}
