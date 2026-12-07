package main

// The purpose of this program is to accept a set of files that a present locally and a set of files
// that are known to exist in repositories available on the internet and to produce an output
// consisting of files present locally that are unique.
//
// To determine that a file is a duplicate the following rules are used:
// = files with identical MD5 sums are considered identical
// = local files with certain strings in their filepaths are considered to have originated from an internet repository,
//   for example a local file with "/bitsavers/" will not be considered unique
// = any local file whose part # matches that of a remote document will will not be considered unique
// = any local file whose filename matches that of a remote document will will not be considered unique
//
// Any local documents not filtered out by this processing will end up in the final YAMl file.
// This file can then form the basis of further processing to produce a candidate list of files
// to be made available to remote repositories, along with appropriate metdadata.

import (
	"docs-to-yaml/internal/document"
	"flag"
	"fmt"
	"log"
	"strings"
	"unicode"
)

type Document = document.Document

type matchReason int

const (
	matchNone matchReason = iota
	matchMD5
	matchPath
	matchPartNumber
	matchTitle
	matchPartNumberAndTitle
)

type partNumberTitle struct {
	partNumber string
	title      string
}

type remoteDocumentIndex struct {
	md5                 map[string]struct{}
	partNumbers         map[string]struct{}
	titles              map[string]struct{}
	partNumberAndTitles map[partNumberTitle]struct{}
}

// normalisePartNumber returns a canonical form for comparing part numbers.
// It ignores case, hyphens, periods and whitespace.
func normalisePartNumber(partNumber string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '-', r == '.', unicode.IsSpace(r):
			return -1
		default:
			return unicode.ToUpper(r)
		}
	}, partNumber)
}

// normaliseTitle returns a case-insensitive form of a title.
// No punctuation or whitespace normalisation is performed.
func normaliseTitle(title string) string {
	return strings.ToUpper(title)
}

// buildRemoteDocumentIndex builds lookup indexes for remote documents.
func buildRemoteDocumentIndex(remoteDocuments []Document) remoteDocumentIndex {
	index := remoteDocumentIndex{
		md5:                 make(map[string]struct{}),
		partNumbers:         make(map[string]struct{}),
		titles:              make(map[string]struct{}),
		partNumberAndTitles: make(map[partNumberTitle]struct{}),
	}

	for _, doc := range remoteDocuments {
		if doc.Md5 != "" {
			index.md5[doc.Md5] = struct{}{}
		}

		partNumber := normalisePartNumber(doc.PartNum)
		title := normaliseTitle(doc.Title)

		if partNumber != "" {
			index.partNumbers[partNumber] = struct{}{}
		}

		if title != "" {
			index.titles[title] = struct{}{}
		}

		if partNumber != "" && title != "" {
			index.partNumberAndTitles[partNumberTitle{
				partNumber: partNumber,
				title:      title,
			}] = struct{}{}
		}
	}

	return index
}

type matchingStrictness string

const (
	matchingStrictnessMD5       matchingStrictness = "md5"
	matchingStrictnessNormal    matchingStrictness = "normal"
	matchingStrictnessLoose     matchingStrictness = "loose"
	matchingStrictnessVeryLoose matchingStrictness = "very-loose"
)

var partialPathsToReject = []string{
	"/metadata/",
	"/bitsavers/",
	"/chook/",
	"/MDS/1994-",
}

// findMatch returns the primary reason why a local document should be excluded.
func findMatch(localDoc Document, remoteIndex remoteDocumentIndex, strictness matchingStrictness) matchReason {
	if strictness != matchingStrictnessMD5 && hasRejectedPath(localDoc.Filepath) {
		return matchPath
	}

	if localDoc.Md5 != "" {
		if _, found := remoteIndex.md5[localDoc.Md5]; found {
			return matchMD5
		}
	}

	if strictness == matchingStrictnessLoose {
		partNumber := normalisePartNumber(localDoc.PartNum)
		title := normaliseTitle(localDoc.Title)

		if partNumber != "" && title != "" {
			if _, found := remoteIndex.partNumberAndTitles[partNumberTitle{
				partNumber: partNumber,
				title:      title,
			}]; found {
				return matchPartNumberAndTitle
			}
		}
	}

	if strictness == matchingStrictnessVeryLoose {
		partNumber := normalisePartNumber(localDoc.PartNum)
		if partNumber != "" {
			if _, found := remoteIndex.partNumbers[partNumber]; found {
				return matchPartNumber
			}
		}

		title := normaliseTitle(localDoc.Title)
		if title != "" {
			if _, found := remoteIndex.titles[title]; found {
				return matchTitle
			}
		}
	}

	return matchNone
}

func hasRejectedPath(filepath string) bool {
	for _, partialPath := range partialPathsToReject {
		if strings.Contains(filepath, partialPath) {
			return true
		}
	}
	return false
}

// Main entry point.
// Processes the indirect file.
// For each entry, parses the specified HTML file.
// Finally outputs the cumulative YAML file.
func main() {
	localYamlFiles := make([]string, 0)
	remoteYamlFiles := make([]string, 0)

	flag.Func("local", "specify a set of YAML files describing local documents", func(s string) error {
		localYamlFiles = append(localYamlFiles, s)
		return nil
	})

	flag.Func("remote", "specify a set of YAML files describing remote documents", func(s string) error {
		remoteYamlFiles = append(remoteYamlFiles, s)
		return nil
	})

	strictness := flag.String("matching-strictness", string(matchingStrictnessNormal),
		"matching strictness: md5, normal, loose or very-loose")
	verbose := flag.Bool("verbose", false, "Enable verbose reporting")
	yamlOutputFilename := flag.String("yaml", "", "filepath of the output file to hold the generated YAML")

	flag.Parse()

	mode := matchingStrictness(*strictness)
	switch mode {
	case matchingStrictnessMD5,
		matchingStrictnessNormal,
		matchingStrictnessLoose,
		matchingStrictnessVeryLoose:
	default:
		log.Fatalf("invalid matching strictness %q", *strictness)
	}

	localDocuments, err := readDocumentsFromYamlFiles(localYamlFiles)
	if err != nil {
		log.Fatal(err)
	}

	var remoteDocuments []Document
	remoteDocuments, err = readDocumentsFromYamlFiles(remoteYamlFiles)
	if err != nil {
		log.Fatal(err)
	}

	remoteIndex := buildRemoteDocumentIndex(remoteDocuments)

	if *verbose {
		fmt.Printf("Found %d local documents\n", len(localDocuments))
		fmt.Printf("Found %d remote documents\n", len(remoteDocuments))
		fmt.Printf("Matching strictness: %s\n", mode)
	}

	// Check all local documents have an MD5 before attempting any matching.
	localMissingMd5 := 0
	for _, localDoc := range localDocuments {
		if localDoc.Md5 == "" {
			fmt.Printf("Local MD5 missing: %s\n", localDoc.Filepath)
			localMissingMd5++
		}
	}

	if localMissingMd5 > 0 {
		log.Fatalf("found %d local documents with missing MD5; aborting", localMissingMd5)
	}

	uniqueGroups := make(document.DocumentGroupsMap)

	locallyUnique := 0
	matchedMD5 := 0
	matchedPath := 0
	matchedPN := 0
	matchedTitle := 0

	for _, localDoc := range localDocuments {
		reason := findMatch(localDoc, remoteIndex, mode)
		if reason != matchNone {
			switch reason {
			case matchMD5:
				matchedMD5++
			case matchPath:
				matchedPath++
			case matchPartNumber:
				matchedPN++
			case matchTitle:
				matchedTitle++
			case matchPartNumberAndTitle:
				matchedPN++
				matchedTitle++
			}
			continue
		}
		if *verbose {
			fmt.Printf("Not found remotely: %s\n", localDoc.Filepath)
		}

		group, found := uniqueGroups[localDoc.Md5]
		if !found {
			newGroup, err := document.NewDocumentGroup(localDoc)
			if err != nil {
				log.Fatal(err)
			}
			uniqueGroups[localDoc.Md5] = *newGroup
		} else {
			if err := group.Add(localDoc); err != nil {
				log.Fatal(err)
			}
			uniqueGroups[localDoc.Md5] = group
		}

		locallyUnique++
	}

	fmt.Printf("Local files with missing MD5 checksum: %d\n", localMissingMd5)
	fmt.Printf("Local files dropped by MD5:            %d\n", matchedMD5)
	fmt.Printf("Local files dropped by path portion:   %d\n", matchedPath)
	fmt.Printf("Local files dropped by part number:    %d\n", matchedPN)
	fmt.Printf("Local files dropped by title:          %d\n", matchedTitle)
	fmt.Printf("Local files that are unique:           %d\n", locallyUnique)

	if *yamlOutputFilename != "" {
		if err := document.WriteDocumentGroupsToYaml(uniqueGroups, *yamlOutputFilename); err != nil {
			log.Fatal(err)
		}
	}
}

// readDocumentsFromYamlFiles reads grouped YAML files and returns all
// documents contained in them.
func readDocumentsFromYamlFiles(filenames []string) ([]Document, error) {
	var documents []Document

	for _, filename := range filenames {
		groups, err := document.ReadDocumentGroupsFromYaml(filename)
		if err != nil {
			return nil, fmt.Errorf("failed to read %q: %w", filename, err)
		}

		for _, group := range groups {
			documents = append(documents, group.Documents...)
		}
	}

	return documents, nil
}
