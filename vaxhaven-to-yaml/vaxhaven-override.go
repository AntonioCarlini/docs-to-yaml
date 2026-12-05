package main

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"sort"

	"docs-to-yaml/internal/persistentstore"

	"gopkg.in/yaml.v2"
)

// VaxHavenOverride contains optional authoritative metadata for a VAX Haven URL.
type VaxHavenOverride struct {
	Md5         string          `yaml:"md5"`
	FileSize    int64           `yaml:"filesize"`
	PartNum     string          `yaml:"part_num"`
	Title       string          `yaml:"title"`
	URLVerified bool            `yaml:"url_verified"`
	Fields      map[string]bool `yaml:"-"`
}

// VaxHavenOverrides contains overrides indexed by their URL.
type VaxHavenOverrides map[string]VaxHavenOverride

// VaxHavenWarning describes a problem encountered while resolving VAX Haven documents.
type VaxHavenWarning struct {
	URL     string
	Code    string
	Message string
}

// VaxHavenResolution contains resolved documents and any warnings.
type VaxHavenResolution struct {
	DocumentsByURL VaxHavenDocumentsByURL
	Warnings       []VaxHavenWarning
}

const (
	warningOverrideURLNotFound = "override_url_not_found"
	warningOverrideNoMatch     = "override_no_match"
	warningOverrideAmbiguous   = "override_ambiguous"
	warningOverrideIncomplete  = "override_incomplete"
	warningURLMetadataConflict = "url_metadata_conflict"
)

var validOverrideMd5 = regexp.MustCompile(`^[0-9a-f]{32}$`)

// VaxHavenResolutionSummary contains counts describing a resolution result.
type VaxHavenResolutionSummary struct {
	URLCount       int
	DocumentCount  int
	WarningCount   int
	WarningsByCode map[string]int
}

// SummariseVaxHavenResolution calculates summary counts for a resolution result.
func SummariseVaxHavenResolution(
	resolution VaxHavenResolution,
) VaxHavenResolutionSummary {
	summary := VaxHavenResolutionSummary{
		URLCount:       len(resolution.DocumentsByURL),
		WarningsByCode: make(map[string]int),
	}

	for _, documents := range resolution.DocumentsByURL {
		summary.DocumentCount += len(documents)
	}

	for _, warning := range resolution.Warnings {
		summary.WarningCount++
		summary.WarningsByCode[warning.Code]++
	}

	return summary
}

// LoadVaxHavenOverrides reads and validates a VAX Haven override file.
func LoadVaxHavenOverrides(filename string) (VaxHavenOverrides, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read override file %q: %w", filename, err)
	}

	var entries yaml.MapSlice
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("failed to parse override file %q: %w", filename, err)
	}

	overrides := make(VaxHavenOverrides, len(entries))

	for _, entry := range entries {
		urlKey, ok := entry.Key.(string)
		if !ok || urlKey == "" {
			return nil, fmt.Errorf("override file %q contains an empty or non-string URL key", filename)
		}

		if _, exists := overrides[urlKey]; exists {
			return nil, fmt.Errorf("override file %q contains duplicate URL %q", filename, urlKey)
		}

		parsedURL, err := url.Parse(urlKey)
		if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
			return nil, fmt.Errorf("override file %q contains invalid URL %q", filename, urlKey)
		}

		fields, ok := entry.Value.(yaml.MapSlice)
		if !ok {
			return nil, fmt.Errorf("override for %q must contain a mapping", urlKey)
		}

		seenFields := make(map[string]bool, len(fields))
		for _, field := range fields {
			name, ok := field.Key.(string)
			if !ok {
				return nil, fmt.Errorf("override for %q contains a non-string field name", urlKey)
			}

			switch name {
			case "md5", "filesize", "part_num", "title", "url_verified":
			default:
				return nil, fmt.Errorf("override for %q contains unknown field %q", urlKey, name)
			}

			if seenFields[name] {
				return nil, fmt.Errorf("override for %q contains duplicate field %q", urlKey, name)
			}
			seenFields[name] = true
		}

		encoded, err := yaml.Marshal(entry.Value)
		if err != nil {
			return nil, fmt.Errorf("failed to decode override for %q: %w", urlKey, err)
		}

		var override VaxHavenOverride
		if err := yaml.Unmarshal(encoded, &override); err != nil {
			return nil, fmt.Errorf("invalid override for %q: %w", urlKey, err)
		}

		if override.Md5 != "" && !validOverrideMd5.MatchString(override.Md5) {
			return nil, fmt.Errorf("override for %q has invalid MD5 %q", urlKey, override.Md5)
		}

		if override.FileSize < 0 {
			return nil, fmt.Errorf("override for %q has negative file size %d", urlKey, override.FileSize)
		}

		override.Fields = seenFields
		overrides[urlKey] = override
	}

	return overrides, nil
}

// ResolveVaxHavenDocuments resolves VAX Haven metadata using overrides and
// the existing MD5 cache. The MD5 store is read-only.
func ResolveVaxHavenDocuments(
	documentsByURL VaxHavenDocumentsByURL,
	overrides VaxHavenOverrides,
	md5Store *persistentstore.Store[string, string],
) VaxHavenResolution {
	result := VaxHavenResolution{
		DocumentsByURL: make(VaxHavenDocumentsByURL),
		Warnings:       []VaxHavenWarning{},
	}

	// Process indexed URLs in a deterministic order.
	urls := make([]string, 0, len(documentsByURL))
	for documentURL := range documentsByURL {
		urls = append(urls, documentURL)
	}
	sort.Strings(urls)

	for _, documentURL := range urls {
		documents := documentsByURL[documentURL]
		override, hasOverride := overrides[documentURL]

		// Apply an existing cached MD5 to every record for this URL.
		cachedMd5 := ""
		if md5Store != nil {
			cachedMd5, _ = md5Store.Lookup(documentURL)
		}

		for i := range documents {
			if cachedMd5 != "" {
				documents[i].Md5 = cachedMd5
			}
		}

		if len(documents) > 1 {
			result.Warnings = append(result.Warnings, VaxHavenWarning{
				URL:     documentURL,
				Code:    warningURLMetadataConflict,
				Message: fmt.Sprintf("%d distinct metadata records share this URL", len(documents)),
			})
		}

		if !hasOverride {
			result.DocumentsByURL[documentURL] = documents
			continue
		}

		// Find records matching all metadata fields explicitly supplied
		// by the override.
		var matchingIndices []int
		for i, doc := range documents {
			if overrideMatchesDocument(override, doc) {
				matchingIndices = append(matchingIndices, i)
			}
		}

		switch len(matchingIndices) {
		case 0:
			result.Warnings = append(result.Warnings, VaxHavenWarning{
				URL:     documentURL,
				Code:    warningOverrideNoMatch,
				Message: "No VAX Haven metadata record matches the supplied override fields; the VAX Haven records are retained",
			})

		case 1:
			doc := &documents[matchingIndices[0]]

			// The existing cache takes precedence over an override MD5.
			if cachedMd5 == "" && override.Fields["md5"] {
				doc.Md5 = override.Md5
			}

			if override.Fields["filesize"] {
				doc.Size = override.FileSize
			}

		default:
			result.Warnings = append(result.Warnings, VaxHavenWarning{
				URL:     documentURL,
				Code:    warningOverrideAmbiguous,
				Message: fmt.Sprintf("%d VAX Haven metadata records match the supplied override fields; the override has not been applied", len(matchingIndices)),
			})
		}

		result.DocumentsByURL[documentURL] = documents
	}

	// Process overrides whose URLs are absent from the current index.
	overrideURLs := make([]string, 0, len(overrides))
	for documentURL := range overrides {
		overrideURLs = append(overrideURLs, documentURL)
	}
	sort.Strings(overrideURLs)

	for _, documentURL := range overrideURLs {
		if _, exists := documentsByURL[documentURL]; exists {
			continue
		}

		override := overrides[documentURL]

		if !override.URLVerified {
			result.Warnings = append(result.Warnings, VaxHavenWarning{
				URL:     documentURL,
				Code:    warningOverrideURLNotFound,
				Message: "Override URL is absent from the current VAX Haven index and has not been verified",
			})
			continue
		}

		// A verified URL can be added independently only when its
		// essential document identity fields have been supplied.
		if !override.Fields["md5"] || override.Md5 == "" ||
			!override.Fields["part_num"] || override.PartNum == "" ||
			!override.Fields["title"] || override.Title == "" {
			result.Warnings = append(result.Warnings, VaxHavenWarning{
				URL:     documentURL,
				Code:    warningOverrideIncomplete,
				Message: "Verified URL has insufficient override data; MD5, part number and title are required",
			})
			continue
		}

		doc := Document{
			Md5:       override.Md5,
			PartNum:   override.PartNum,
			Title:     override.Title,
			PublicUrl: documentURL,
		}

		if override.Fields["filesize"] {
			doc.Size = override.FileSize
		}

		// An existing cache entry takes precedence over the override.
		if md5Store != nil {
			if cachedMd5, found := md5Store.Lookup(documentURL); found && cachedMd5 != "" {
				doc.Md5 = cachedMd5
			}
		}

		result.DocumentsByURL[documentURL] = []Document{doc}
	}

	return result
}

// overrideMatchesDocument reports whether a document matches all supplied
// metadata fields in an override.
func overrideMatchesDocument(override VaxHavenOverride, doc Document) bool {
	if override.Fields["part_num"] && doc.PartNum != override.PartNum {
		return false
	}

	if override.Fields["title"] && doc.Title != override.Title {
		return false
	}

	if override.Fields["filesize"] && doc.Size != 0 &&
		doc.Size != override.FileSize {
		return false
	}

	if override.Fields["md5"] && doc.Md5 != "" &&
		doc.Md5 != override.Md5 {
		return false
	}

	return true
}
