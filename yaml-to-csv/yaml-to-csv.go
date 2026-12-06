package main

import (
	"docs-to-yaml/internal/document"
	"docs-to-yaml/internal/indexcsv"
	"flag"
	"fmt"
	"log"
)

type Document = document.Document

// The purpose of this program is to combine document indexes from one or
// more YAML files and produce a CSV index.
//
// The YAML files contain groups of documents. Each group may contain
// multiple entries representing the same document at different locations.
// The CSV output contains one record for each distinct document location.
//
// When the same location appears in more than one input file, only the
// first occurrence is retained. This is particularly useful when combining
// indexes that may contain overlapping entries, such as the Manx index.

func main() {
	verbose := flag.Bool("verbose", false, "Enable verbose reporting")
	csvOutputFilename := flag.String("csv", "", "filepath of the output file to hold the generated CSV")
	flag.Parse()

	if *csvOutputFilename == "" {
		log.Fatal("Please supply a filespec for the output CSV")
	}

	documents, err := loadDocuments(flag.Args(), *verbose)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d records in total\n", len(documents))

	err = indexcsv.WriteDocumentsToCsv(documents, *csvOutputFilename)
	if err != nil {
		log.Fatal("Error writing CSV: ", err)
	}
}

// loadDocuments reads grouped documents from the supplied YAML files,
// combining them into a single slice and removing duplicate locations.
//
// Documents are considered duplicates when they have the same filepath or,
// if no filepath is available, the same public URL. Documents without either
// location are retained, but a warning is printed.
func loadDocuments(yamlFiles []string, verbose bool) ([]Document, error) {
	var documents []Document
	seenLocations := make(map[string]struct{})

	for _, yamlFile := range yamlFiles {
		if verbose {
			fmt.Printf("Processing YAML file: [%s]\n", yamlFile)
		}

		groups, err := document.ReadDocumentGroupsFromYaml(yamlFile)
		if err != nil {
			return nil, fmt.Errorf("error reading %s: %w", yamlFile, err)
		}

		fileDocumentCount := 0

		for _, group := range groups {
			for _, doc := range group.Documents {
				fileDocumentCount++

				locationKey := documentLocationKey(doc)
				if locationKey == "" {
					fmt.Printf("Warning: document in %s has no filepath or public URL; retaining it\n", yamlFile)
					documents = append(documents, doc)
					continue
				}

				if _, found := seenLocations[locationKey]; found {
					if verbose {
						fmt.Printf("Warning: duplicate document location %q in %s; skipping\n", locationKey, yamlFile)
					}
					continue
				}

				seenLocations[locationKey] = struct{}{}
				documents = append(documents, doc)
			}
		}

		if verbose {
			fmt.Printf("Finished processing %s: found %d documents, %d CSV records so far\n",
				yamlFile, fileDocumentCount, len(documents))
		}
	}

	return documents, nil
}

// documentLocationKey returns a key identifying a document's location.
// A filepath takes precedence over a public URL when both are present.
func documentLocationKey(doc Document) string {
	if doc.Filepath != "" {
		return "filepath:" + doc.Filepath
	}
	if doc.PublicUrl != "" {
		return "url:" + doc.PublicUrl
	}
	return ""
}
