package document

import (
	"fmt"
	"os"
	"sort"

	"gopkg.in/yaml.v2"
)

// DocumentsMap represents documents indexed by a key, typically an MD5
// checksum, part number or title.
type DocumentsMap map[string]Document

// DocumentGroupsMap represents groups of documents indexed by a key,
// typically an MD5 checksum.
type DocumentGroupsMap map[string]DocumentGroup

// ReadDocumentsFromYaml reads a YAML file containing a map of Documents.
func ReadDocumentsFromYaml(filename string) (DocumentsMap, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read YAML file %q: %w", filename, err)
	}

	var documents DocumentsMap
	if err := yaml.Unmarshal(data, &documents); err != nil {
		return nil, fmt.Errorf("failed to unmarshal documents from %q: %w", filename, err)
	}

	if documents == nil {
		documents = make(DocumentsMap)
	}

	return documents, nil
}

// WriteDocumentsToYaml writes a map of Documents to a YAML file.
// Entries are ordered by Document.ComparisonString.
func WriteDocumentsToYaml(documents DocumentsMap, filename string) error {
	keys := make([]string, 0, len(documents))
	for key := range documents {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		return ComparisonString(documents[keys[i]]) <
			ComparisonString(documents[keys[j]])
	})

	var data []byte

	for _, key := range keys {
		entry, err := yaml.Marshal(map[string]Document{
			key: documents[key],
		})
		if err != nil {
			return fmt.Errorf("failed to marshal document %q: %w", key, err)
		}
		data = append(data, entry...)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write YAML file %q: %w", filename, err)
	}

	return nil
}

// ReadDocumentGroupsFromYaml reads a YAML file containing groups of Documents.
// Each mapping value in the YAML file is a sequence of Documents.
func ReadDocumentGroupsFromYaml(filename string) (DocumentGroupsMap, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read YAML file %q: %w", filename, err)
	}

	var entries map[string][]Document
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("failed to unmarshal document groups from %q: %w", filename, err)
	}

	groups := make(DocumentGroupsMap, len(entries))

	for key, documents := range entries {
		if len(documents) == 0 {
			return nil, fmt.Errorf("document group %q contains no documents", key)
		}

		group, err := NewDocumentGroup(documents[0])
		if err != nil {
			return nil, fmt.Errorf("invalid first document in group %q: %w", key, err)
		}

		for _, doc := range documents[1:] {
			if err := group.Add(doc); err != nil {
				return nil, fmt.Errorf("invalid document in group %q: %w", key, err)
			}
		}

		groups[key] = *group
	}

	return groups, nil
}

// WriteDocumentGroupsToYaml writes a map of DocumentGroups to a YAML file.
// Each mapping value is written as a sequence of Documents, without the
// DocumentGroup struct fields.
func WriteDocumentGroupsToYaml(groups DocumentGroupsMap, filename string) error {
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}

	for _, key := range keys {
		if len(groups[key].Documents) == 0 {
			return fmt.Errorf("document group %q contains no documents", key)
		}
	}

	// Order groups by the ComparisonString of their first document.
	sort.Slice(keys, func(i, j int) bool {
		return ComparisonString(groups[keys[i]].Documents[0]) <
			ComparisonString(groups[keys[j]].Documents[0])
	})

	var data []byte

	for _, key := range keys {
		group := groups[key]

		// Reconstruct the group to check its MD5 and document consistency.
		checkedGroup, err := NewDocumentGroup(group.Documents[0])
		if err != nil {
			return fmt.Errorf("invalid first document in group %q: %w", key, err)
		}

		if checkedGroup.Md5 != group.Md5 {
			return fmt.Errorf("MD5 mismatch in group %q: group has %q, documents have %q",
				key, group.Md5, checkedGroup.Md5)
		}

		for _, doc := range group.Documents[1:] {
			if err := checkedGroup.Add(doc); err != nil {
				return fmt.Errorf("invalid document in group %q: %w", key, err)
			}
		}

		entry, err := yaml.Marshal(map[string][]Document{
			key: group.Documents,
		})
		if err != nil {
			return fmt.Errorf("failed to marshal document group %q: %w", key, err)
		}
		data = append(data, entry...)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write YAML file %q: %w", filename, err)
	}

	return nil
}
