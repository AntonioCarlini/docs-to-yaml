package main

import (
	"docs-to-yaml/internal/document"
	"docs-to-yaml/internal/persistentstore"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// This program takes the a subset of VaxHaven documentation index pages and the set of known VaxHaven documents
// and updates the latter with new information from the former.
// As a side effect the File Size Store may be updated with new values.

type Document = document.Document

type Store = persistentstore.Store[string, int64]

type VaxHavenDocumentsByURL map[string][]Document

var vaxhaven_prefix = "http://www.vaxhaven.com"

func main() {
	vaxhavenData := "data/VaxHaven.txt"
	outputFile := flag.String("yaml-output", "", "filepath of the output file to hold the generated yaml")
	overrideFile := flag.String("override", "", "optional filepath of the VAX Haven override YAML file")

	fileSizeStoreFilename := "cache/filesize.store"
	md5StoreFilename := "cache/md5.store"
	verbose := false

	flag.Parse()

	if *outputFile == "" {
		log.Fatal("--yaml-output is mandatory - specify an output YAML file")
	}

	// Load and validate overrides before initialising caches or parsing data.
	var overrides VaxHavenOverrides
	if *overrideFile != "" {
		loadedOverrides, err := LoadVaxHavenOverrides(*overrideFile)
		if err != nil {
			log.Fatal(err)
		}
		overrides = loadedOverrides
	}

	// Initialise the filesize store.
	fileSizeStoreInstantiation := persistentstore.Store[string, int64]{}
	fileSizeStore, err := fileSizeStoreInstantiation.Init(fileSizeStoreFilename, true, verbose)
	if err != nil {
		log.Fatalf("Problem initialising FileSize store: %+v", err)
	}

	if !verbose {
		fmt.Println("Size of new FileSize store: ", len(fileSizeStore.Data))
	}

	// Initialise the MD5 store as read-only, following Bitsavers.
	md5StoreInstantiation := persistentstore.Store[string, string]{}
	md5Store, err := md5StoreInstantiation.Init(md5StoreFilename, false, verbose)
	if err != nil {
		log.Fatalf("Problem initialising MD5 store: %+v", err)
	}

	// The interesting data looks like this:
	// <tr>
	// <td><a href="/images/d/dd/AA-0196C-TK.pdf" class="internal" title="AA-0196C-TK.pdf">AA-0196C-TK</a></td>
	// <td>DECsystem10/20 ALGOL Programmer's Guide</td>
	// <td>1977 April
	// </td></tr>
	//
	// So the part number, document title, date and path are all available

	// Parse the VAX Haven index and resolve duplicate records and overrides.
	documentsByURL := ParseNewData(vaxhavenData, fileSizeStore, verbose, overrides)

	resolution := ResolveVaxHavenDocuments(documentsByURL, overrides, md5Store)

	summary := SummariseVaxHavenResolution(resolution)

	fmt.Printf(
		"VAX Haven resolution: %d URLs, %d documents, %d overrides applied, %d warnings\n",
		summary.URLCount,
		summary.DocumentCount,
		summary.OverridesApplied,
		summary.WarningCount,
	)

	warningCodes := make([]string, 0, len(summary.WarningsByCode))
	for code := range summary.WarningsByCode {
		warningCodes = append(warningCodes, code)
	}
	sort.Strings(warningCodes)

	for _, code := range warningCodes {
		fmt.Printf("  %s: %d\n", code, summary.WarningsByCode[code])
	}

	for _, warning := range resolution.Warnings {
		log.Printf("VAX Haven warning [%s] %s: %s",
			warning.Code, warning.URL, warning.Message)
	}

	documentGroups, err := BuildVaxHavenDocumentGroups(resolution.DocumentsByURL)
	if err != nil {
		log.Fatal("Failed to create VAX Haven document groups: ", err)
	}

	if err := document.WriteDocumentGroupsToYaml(documentGroups, *outputFile); err != nil {
		log.Fatal("Failed YAML write: ", err)
	}

	// Persist filesize information. The MD5 store is deliberately read-only.
	fileSizeStore.Save(fileSizeStoreFilename)
}

// This function parses the VaxHaven HTML that indexes the documents and produces a set of
// corresponding YAML data. The input HTML should be a concatenation of the individual VaxHaven
// documentation index pages.
func ParseNewData(filename string, fileSizeStore *Store, verbose bool, overrides VaxHavenOverrides) VaxHavenDocumentsByURL {
	file, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}

	documentsByURL := make(VaxHavenDocumentsByURL)

	r_rows := regexp.MustCompile(`(?ms)<tr>(.*?)</tr>`)
	r_data := regexp.MustCompile(`(?ms)<td>\s*<a\s+href="(.*?)".*?>(.*?)</a></td>.*?<td>(.*?)</td>.*?<td>(.*?)</td>`)
	r_data_no_date := regexp.MustCompile(`(?ms)<td>\s*<a\s+href="(.*?)".*?>(.*?)</a></td>.*?<td>(.*?)</td>`)

	rows := r_rows.FindAllStringSubmatch(string(file), -1)
	fmt.Println("Found ", len(rows), "matches")

	for i, match := range rows {
		data := r_data.FindAllStringSubmatch(match[1], -1)
		docDate := ""

		if data == nil {
			data = r_data_no_date.FindAllStringSubmatch(match[1], -1)
			if data == nil {
				fmt.Println("No match at all for [", match[1], "] #", i)
				continue
			}
		} else {
			docDate = data[0][4]
		}

		newDocument := CreateVaxHavenDocument(vaxhaven_prefix + data[0][1])
		newDocument.PartNum = strings.TrimSpace(data[0][2])
		newDocument.Title = strings.TrimSuffix(strings.TrimSpace(data[0][3]), "\n")

		if len(data[0]) >= 4 {
			newDocument.PubDate = ConvertVaxHavenDate(docDate)
			if newDocument.PubDate == "XXXX" {
				fmt.Printf("Suspicious date [%s] for %s (%s)\n",
					docDate, newDocument.Title, newDocument.PublicUrl)
			}
		}

		url := newDocument.PublicUrl

		// Avoid adding an exact duplicate VAX Haven entry.
		duplicate := false
		for _, existing := range documentsByURL[url] {
			if existing.PartNum == newDocument.PartNum &&
				existing.Title == newDocument.Title {
				duplicate = true
				break
			}
		}

		if !duplicate {
			fileSize, err := CalculatefileSize(newDocument.PublicUrl, fileSizeStore, verbose)
			if err != nil {
				log.Fatal(err)
			}
			newDocument.Size = fileSize

			documentsByURL[url] = append(documentsByURL[url], newDocument)
		}
	}

	fmt.Println("Number of URLs found: ", len(documentsByURL))
	return documentsByURL
}

// This function function creates a Document struct with some default values set.
func CreateVaxHavenDocument(path string) Document {
	var newDocument Document
	newDocument.Md5 = ""
	newDocument.PubDate = ""
	newDocument.PdfCreator = ""
	newDocument.PdfProducer = ""
	newDocument.PdfVersion = ""
	newDocument.PdfModified = ""
	newDocument.Collection = "VaxHaven"
	newDocument.Size = 0
	newDocument.PublicUrl = path

	return newDocument
}

// Takes a VAXHaven date, in the format "YYYY Month", where "Month"
// is specified in full, and converts intoa string of the form "YYYY-MM".
func ConvertVaxHavenDate(date string) string {
	date = strings.TrimSpace(date)

	// A blank date is allowed
	// At least some entries have a date that is "-"; treat that as a blank date rather than an error
	if date == "" || date == "-" {
		return ""
	}
	if len(date) < 4 {
		fmt.Println("TO FIX: Suspicious date [A]: [", date, "]")
		return "XXXX"
	}

	// Check for year-only (4 digits)
	if len(date) == 4 {
		// If all digits, treat as year
		if _, err := strconv.Atoi(date); err == nil {
			return date
		}
	}

	// Expect at least "YYYY M"
	if len(date) < 5 {
		fmt.Println("TO FIX: Suspicious date [B]: [", date, "]")
		return "XXXX"
	}

	year := date[0:4]
	// Ensure the extracted 4 characters are actually a valid number
	if _, err := strconv.Atoi(year); err != nil {
		fmt.Printf("TO FIX: Suspicious year format [%s] in date [%s]\n", year, date)
		return "XXXX"
	}

	month := strings.ToLower(strings.TrimSpace(date[5:]))
	result := "YYYY-MM"
	if len(month) < 1 {
		result = year
	} else {
		// If the title ends with a three letter month abbreviation (the first letter capitalised) and a plausible two digit year, then pull that out as a publication date.
		var monthNames = map[string]string{"january": "01", "february": "02", "march": "03", "april": "04", "may": "05", "june": "06", "july": "07", "august": "08", "september": "09", "october": "10", "november": "11", "december": "12"}
		if monthNumber, ok := monthNames[month]; ok {
			result = year + "-" + monthNumber
		} else {
			log.Fatalf("Bad date: [%s] year=[%s] month=[%s]", date, year, month)
		}
	}
	return result
}

// Return the fileSize for the specified file.
// Start by looking up the filename (path) in the store and return a pre-computed fileSize sum if found.
// Otherwise, compute the fileSize sum, add the entry to the store and return the computed fileSize sum.
var tempCount int = 0

func CalculatefileSize(filename string, fileSizeStore *Store, verbose bool) (int64, error) {

	// Lookup the filename (path) in the store; if found report that as the fileSize sum
	if fileSize, found := fileSizeStore.Lookup(filename); found {
		if verbose {
			fmt.Printf("fileSize Store: Found %d for %s\n", fileSize, filename)
		}
		return fileSize, nil
	}
	tempCount += 1
	if tempCount > 10000 {
		fmt.Println("Too many URL lookups")
		return 0, nil
	}

	// The filename (path) is not in the store.
	// Ask for the remote file size
	url := filename
	resp, err := http.Head(url)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	time.Sleep(2 * time.Second)
	fileSize, _ := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64)
	fmt.Printf("fileSize Store: saved %d for %s\n", fileSize, filename)
	fileSizeStore.Update(filename, fileSize)

	return fileSize, nil
}

// BuildVaxHavenDocumentGroups converts resolved VAX Haven documents into
// document groups. Documents with matching MD5 checksums are grouped;
// documents without MD5 checksums remain separate singleton groups.
func BuildVaxHavenDocumentGroups(
	documentsByURL VaxHavenDocumentsByURL,
) (document.DocumentGroupsMap, error) {
	documentGroups := make(document.DocumentGroupsMap)

	for _, documents := range documentsByURL {
		for _, newDocument := range documents {
			if newDocument.Md5 != "" {
				key := newDocument.Md5

				group, exists := documentGroups[key]
				if exists {
					if err := group.Add(newDocument); err != nil {
						return nil, fmt.Errorf(
							"failed to add VAX Haven document %q to MD5 group %q: %w",
							newDocument.PublicUrl, key, err,
						)
					}
					documentGroups[key] = group
				} else {
					group, err := document.NewDocumentGroup(newDocument)
					if err != nil {
						return nil, fmt.Errorf(
							"failed to create MD5 group for VAX Haven document %q: %w",
							newDocument.PublicUrl, err,
						)
					}
					documentGroups[key] = *group
				}

				continue
			}

			// Without an MD5, retain the document as a singleton group.
			fallbackKey := "TITLE: " + newDocument.Title
			if newDocument.PartNum != "" {
				fallbackKey = "PART: " + newDocument.PartNum
			}

			key := fallbackKey
			for suffix := 2; ; suffix++ {
				if _, exists := documentGroups[key]; !exists {
					break
				}
				key = fmt.Sprintf("%s (%d)", fallbackKey, suffix)
			}

			group, err := document.NewDocumentGroup(newDocument)
			if err != nil {
				return nil, fmt.Errorf(
					"failed to create singleton group for VAX Haven document %q: %w",
					newDocument.PublicUrl, err,
				)
			}
			documentGroups[key] = *group
		}
	}

	return documentGroups, nil
}
