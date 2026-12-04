package document

import "testing"

const testMd5 = "0123456789abcdef0123456789abcdef"

func TestNewDocumentGroup(t *testing.T) {
	tests := []struct {
		name    string
		md5     string
		wantErr bool
	}{
		{"Valid MD5", testMd5, false},
		{"Empty MD5", "", false},
		{"Uppercase MD5", "0123456789ABCDEF0123456789ABCDEF", true},
		{"Invalid character", "0123456789abcdef0123456789abcdefg", true},
		{"Too short", "0123456789abcdef", true},
		{"Too long", "0123456789abcdef0123456789abcdef0", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := Document{Md5: tt.md5}

			group, err := NewDocumentGroup(doc)

			if (err != nil) != tt.wantErr {
				t.Fatalf("NewDocumentGroup() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if group.Md5 != tt.md5 {
				t.Errorf("group.Md5 = %q, want %q", group.Md5, tt.md5)
			}

			if len(group.Documents) != 1 {
				t.Errorf("len(group.Documents) = %d, want 1", len(group.Documents))
			}
		})
	}
}

func TestDocumentGroupAdd(t *testing.T) {
	tests := []struct {
		name     string
		groupMd5 string
		docMd5   string
		wantErr  bool
	}{
		{"Matching MD5", testMd5, testMd5, false},
		{"Different MD5", testMd5, "abcdef0123456789abcdef0123456789", true},
		{"Empty document MD5", testMd5, "", true},
		{"Invalid document MD5", testMd5, "not-a-checksum", true},
		{"Empty group MD5", "", testMd5, true},
		{"Empty group and document MD5", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialDoc := Document{Md5: tt.groupMd5}
			group, err := NewDocumentGroup(initialDoc)
			if err != nil {
				t.Fatalf("NewDocumentGroup() error = %v", err)
			}

			doc := Document{Md5: tt.docMd5}
			err = group.Add(doc)

			if (err != nil) != tt.wantErr {
				t.Fatalf("Add() error = %v, wantErr %v", err, tt.wantErr)
			}

			wantDocuments := 1
			if !tt.wantErr {
				wantDocuments++
			}

			if len(group.Documents) != wantDocuments {
				t.Errorf("len(group.Documents) = %d, want %d", len(group.Documents), wantDocuments)
			}
		})
	}
}
