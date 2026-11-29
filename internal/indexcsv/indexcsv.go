package indexcsv

import (
	"bytes"
	"docs-to-yaml/internal/document"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

type Document = document.Document

type IndexCsv struct {
	RecordType  string // CSV Record Type
	Title       int64  // Document Title
	Filepath    string // Relative file path of document in collection
	PublicUrl   string // Public repository hosting the document; not necessarily originator of the docuemnt
	PubDate     string // The publication date
	PartNum     string // The manufacturer identifier or part number for the document
	Md5Checksum string // Document MD5 checksum
	Options     string // A string specifying rarer options
}

var CsvHeader = []string{"Record", "Title", "File", "URL", "Date", "Part Number", "MD5 Checksum", "Options"}

func WriteDocumentsToCsv(documents map[string]Document, filePath string) (err error) {

	csvFile, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("CSV file open failed for %s: %w", filePath, err)
	}

	defer func() {
		closeErr := csvFile.Close()
		if err == nil && closeErr != nil {
			err = closeErr
		}
	}()

	csvWriter := csv.NewWriter(csvFile)

	err = csvWriter.Write(CsvHeader)
	if err != nil {
		return fmt.Errorf("error writing CSV header: %w", err)
	}

	for _, doc := range documents {
		err = csvWriter.Write(ConvertDocumentToCsv(doc))
		if err != nil {
			return fmt.Errorf("error writing CSV record: %w", err)
		}
	}

	csvWriter.Flush()

	if err = csvWriter.Error(); err != nil {
		return fmt.Errorf("error flushing CSV writer: %w", err)
	}

	return nil
}

func ReadDocumentsFromCsv(filePath string) (map[string]Document, error) {
	docs := make(map[string]Document)

	content, err := os.ReadFile(filePath)
	if err != nil {
		return docs, fmt.Errorf("CSV file open failed for %s: %w", filePath, err)
	}

	// Read all the records from the CSV.
	reader := csv.NewReader(bytes.NewReader(content))
	reader.FieldsPerRecord = -1

	csvRecords, err := reader.ReadAll()
	if err != nil {
		return docs, fmt.Errorf("CSV record reading error for %s: %w", filePath, err)
	}

	// Every "Doc" record needs to be converted into a Document object.
	for _, rec := range csvRecords {
		if len(rec) == 0 || rec[0] != "Doc" {
			continue
		}

		if len(rec) < 8 {
			return docs, fmt.Errorf("incomplete Doc record in %s: expected at least 7 fields, got %d", filePath, len(rec))
		}

		var newDocument Document

		newDocument.Title = rec[1]
		newDocument.Filepath = rec[2]
		newDocument.PublicUrl = rec[3]
		newDocument.PubDate = rec[4]
		newDocument.PartNum = rec[5]
		newDocument.Md5 = rec[6]

		options := strings.Trim(rec[7], "'")

		for _, option := range strings.Split(options, ";") {
			key, value, found := strings.Cut(option, "=")
			if found && key == "collection" {
				newDocument.Collection = value
				break
			}
		}

		newDocument.Format, err = document.DetermineDocumentFormat(rec[2])
		if err != nil {
			return docs, fmt.Errorf("invalid document format for %s: %w", rec[2], err)
		}

		key := document.BuildKeyFromDocument(newDocument)
		docs[key] = newDocument
	}

	return docs, nil
}

// This table shows the fields in a CSV record and the Document members from which each CSV field is derived.
//
// | Field #  | Contents             | CSV field
// |----------|----------------------|----------------
// |       1  | _ Record type_       | "Doc" (fixed text)
// |       2  | _Document title_     | .Title
// |       3  | _Local file path_    | .Filepath
// |       4  | _Original URL_       | .PublicUrl
// |       5  | _Document date_      | .PubDate
// |       6  | _Part number_        | .PartNum
// |       7  | _Options_            |
//
// The CSV 'options' field contains the following sub-options:
//
//	collection='' taken from Document.Collection
func ConvertDocumentToCsv(doc Document) []string {
	options := fmt.Sprintf("'collection=%s'", doc.Collection)
	return []string{
		"Doc",
		doc.Title,
		doc.Filepath,
		doc.PublicUrl,
		doc.PubDate,
		doc.PartNum,
		doc.Md5,
		options,
	}
}

// Helper for test code
func CsvHeadings() []string {
	return CsvHeader
}
