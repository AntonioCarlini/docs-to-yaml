package main

import (
	"testing"

	"docs-to-yaml/internal/document"
)

const testMd5 = "0123456789abcdef0123456789abcdef"

func makeTestCopy(id, pub int, md5, url string) Copy {
	return Copy{
		Id:     id,
		Pub:    pub,
		Format: "PDF",
		Size:   1024,
		Md5:    md5,
		Url:    url,
	}
}

func makeTestPubMaps() (map[int]Pub, map[int]PubHistory) {
	pubMap := map[int]Pub{
		1: {Id: 1, PubHistory: 101},
		2: {Id: 2, PubHistory: 102},
		3: {Id: 3, PubHistory: 103},
	}

	pubHistoryMap := map[int]PubHistory{
		101: {Id: 101, Part: "PART-1", Title: "First document", PubDate: "1980"},
		102: {Id: 102, Part: "PART-2", Title: "Second document", PubDate: "1981"},
		103: {Id: 103, Part: "", Title: "Third document", PubDate: "1982"},
	}

	return pubMap, pubHistoryMap
}

func TestMakeDocumentGroupsSameMd5(t *testing.T) {
	pubMap, pubHistoryMap := makeTestPubMaps()

	copyTable := []Copy{
		makeTestCopy(1, 1, testMd5, "http://example.com/first.pdf"),
		makeTestCopy(2, 2, testMd5, "http://example.com/second.pdf"),
	}

	groups, md5Map, err := MakeDocumentGroups(copyTable, pubMap, pubHistoryMap)
	if err != nil {
		t.Fatalf("MakeDocumentGroups() error = %v", err)
	}

	group, ok := groups[testMd5]
	if !ok {
		t.Fatalf("expected group %q", testMd5)
	}
	if len(group.Documents) != 2 {
		t.Fatalf("group contains %d documents, want 2", len(group.Documents))
	}
	if group.Md5 != testMd5 {
		t.Errorf("group MD5 = %q, want %q", group.Md5, testMd5)
	}
	if group.Documents[0].PublicUrl != "http://example.com/first.pdf" {
		t.Errorf("first document URL = %q", group.Documents[0].PublicUrl)
	}
	if group.Documents[1].PublicUrl != "http://example.com/second.pdf" {
		t.Errorf("second document URL = %q", group.Documents[1].PublicUrl)
	}

	urls := md5Map[testMd5]
	if len(urls) != 2 {
		t.Fatalf("MD5 URL list contains %d URLs, want 2", len(urls))
	}
	if urls[0] != "http://example.com/first.pdf" ||
		urls[1] != "http://example.com/second.pdf" {
		t.Errorf("MD5 URL list = %v", urls)
	}
}

func TestMakeDocumentGroupsDuplicateURL(t *testing.T) {
	pubMap, pubHistoryMap := makeTestPubMaps()

	url := "http://example.com/document.pdf"
	copyTable := []Copy{
		makeTestCopy(1, 1, testMd5, url),
		makeTestCopy(2, 2, testMd5, url),
	}

	groups, md5Map, err := MakeDocumentGroups(copyTable, pubMap, pubHistoryMap)
	if err != nil {
		t.Fatalf("MakeDocumentGroups() error = %v", err)
	}

	if got := len(groups[testMd5].Documents); got != 2 {
		t.Errorf("group contains %d documents, want 2", got)
	}
	if got := len(md5Map[testMd5]); got != 1 {
		t.Errorf("MD5 URL list contains %d URLs, want 1", got)
	}
}

func TestMakeDocumentGroupsMissingMd5(t *testing.T) {
	pubMap, pubHistoryMap := makeTestPubMaps()

	copyTable := []Copy{
		makeTestCopy(1, 1, "", "http://example.com/first.pdf"),
		makeTestCopy(2, 2, "", "http://example.com/second.pdf"),
		makeTestCopy(3, 3, "", "http://example.com/third.pdf"),
	}

	groups, md5Map, err := MakeDocumentGroups(copyTable, pubMap, pubHistoryMap)
	if err != nil {
		t.Fatalf("MakeDocumentGroups() error = %v", err)
	}

	if len(groups) != 3 {
		t.Fatalf("got %d groups, want 3", len(groups))
	}
	if len(md5Map) != 0 {
		t.Errorf("MD5 map contains %d entries, want 0", len(md5Map))
	}

	for _, key := range []string{"PART: PART-1", "PART: PART-2", "TITLE: Third document"} {
		group, ok := groups[key]
		if !ok {
			t.Errorf("missing fallback group %q", key)
			continue
		}
		if len(group.Documents) != 1 {
			t.Errorf("group %q contains %d documents, want 1", key, len(group.Documents))
		}
		if group.Documents[0].Md5 != "" {
			t.Errorf("group %q document MD5 = %q, want empty", key, group.Documents[0].Md5)
		}
	}
}

func TestMakeDocumentGroupsFallbackKeyCollisions(t *testing.T) {
	pubMap := map[int]Pub{
		1: {Id: 1, PubHistory: 101},
		2: {Id: 2, PubHistory: 102},
		3: {Id: 3, PubHistory: 103},
		4: {Id: 4, PubHistory: 104},
	}
	pubHistoryMap := map[int]PubHistory{
		101: {Id: 101, Part: "SAME-PART", Title: "First"},
		102: {Id: 102, Part: "SAME-PART", Title: "Second"},
		103: {Id: 103, Title: "Same title"},
		104: {Id: 104, Title: "Same title"},
	}

	copyTable := []Copy{
		makeTestCopy(1, 1, "", "http://example.com/1.pdf"),
		makeTestCopy(2, 2, "", "http://example.com/2.pdf"),
		makeTestCopy(3, 3, "", "http://example.com/3.pdf"),
		makeTestCopy(4, 4, "", "http://example.com/4.pdf"),
	}

	groups, _, err := MakeDocumentGroups(copyTable, pubMap, pubHistoryMap)
	if err != nil {
		t.Fatalf("MakeDocumentGroups() error = %v", err)
	}

	for _, key := range []string{
		"PART: SAME-PART",
		"PART: SAME-PART (2)",
		"TITLE: Same title",
		"TITLE: Same title (2)",
	} {
		if _, ok := groups[key]; !ok {
			t.Errorf("missing fallback group %q", key)
		}
	}
}

func TestMakeDocumentGroupsInvalidMd5(t *testing.T) {
	pubMap, pubHistoryMap := makeTestPubMaps()

	copyTable := []Copy{
		makeTestCopy(1, 1, "not-a-valid-md5", "http://example.com/document.pdf"),
	}

	_, _, err := MakeDocumentGroups(copyTable, pubMap, pubHistoryMap)
	if err == nil {
		t.Fatal("MakeDocumentGroups() error = nil, want invalid MD5 error")
	}
}

func TestMakeDocumentGroupsMissingReferences(t *testing.T) {
	pubMap := map[int]Pub{
		1: {Id: 1, PubHistory: 101},
	}
	pubHistoryMap := map[int]PubHistory{}

	copyTable := []Copy{
		makeTestCopy(1, 99, testMd5, "http://example.com/missing-pub.pdf"),
		makeTestCopy(2, 1, testMd5, "http://example.com/missing-history.pdf"),
	}

	groups, md5Map, err := MakeDocumentGroups(copyTable, pubMap, pubHistoryMap)
	if err != nil {
		t.Fatalf("MakeDocumentGroups() error = %v", err)
	}

	if len(groups) != 0 {
		t.Errorf("got %d groups, want 0", len(groups))
	}
	if len(md5Map) != 0 {
		t.Errorf("got %d MD5 entries, want 0", len(md5Map))
	}
}

func TestMakeDocumentGroupsEmptyInput(t *testing.T) {
	groups, md5Map, err := MakeDocumentGroups(
		nil,
		map[int]Pub{},
		map[int]PubHistory{},
	)
	if err != nil {
		t.Fatalf("MakeDocumentGroups() error = %v", err)
	}

	if len(groups) != 0 {
		t.Errorf("got %d groups, want 0", len(groups))
	}
	if len(md5Map) != 0 {
		t.Errorf("got %d MD5 entries, want 0", len(md5Map))
	}
}

// Ensure the expected group type is used by the generator.
var _ document.DocumentGroupsMap
