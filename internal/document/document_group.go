
package document

import (
	"fmt"
	"regexp"
)

// DocumentGroup represents a document and all known copies of it.
type DocumentGroup struct {
	Md5       string
	Documents []Document
}

var validMd5 = regexp.MustCompile(`^[0-9a-f]{32}$`)

// NewDocumentGroup creates a group containing the supplied document.
//
// An empty MD5 is permitted, but such a group cannot accept additional
// documents.
func NewDocumentGroup(doc Document) (*DocumentGroup, error) {
	if doc.Md5 != "" && !validMd5.MatchString(doc.Md5) {
		return nil, fmt.Errorf("invalid MD5 checksum: %q", doc.Md5)
	}

	return &DocumentGroup{
		Md5:       doc.Md5,
		Documents: []Document{doc},
	}, nil
}

// Add adds another copy of the document to the group.
//
// The document must have a valid MD5 checksum matching the group's MD5.
func (group *DocumentGroup) Add(doc Document) error {
	if !validMd5.MatchString(doc.Md5) {
		return fmt.Errorf("invalid or missing MD5 checksum: %q", doc.Md5)
	}

	if doc.Md5 != group.Md5 {
		return fmt.Errorf("MD5 checksum mismatch: group has %q, document has %q", group.Md5, doc.Md5)
	}

	group.Documents = append(group.Documents, doc)
	return nil
}
