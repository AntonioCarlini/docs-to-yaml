# Document

## Overview

The `document` package defines the common data structures used to represent electronic documents throughout the `docs-to-yaml` project.

It also provides functions for:
- Determining document formats from filenames.
- Extracting document properties from file paths.
- Validating DEC part numbers and publication dates.
- Generating document keys.
- Managing document flags.
- Generating comparison strings.
- Reading and writing individual documents and document groups in YAML.

The package provides two related structures:

- `Document` represents an individual copy of an electronic document in a specific location in a particular collection.
- `DocumentGroup` represents a document and its known copies, identified by a shared MD5 checksum.

## Document structure

The `Document` struct represents the metadata associated with an individual electronic document.

| Field | Type | Description |
|---|---|---|
| `Format` | `string` | File format (PDF, TXT, etc.). |
| `Size` | `int64` | File size in bytes. |
| `Md5` | `string` | MD5 checksum of the file. |
| `Title` | `string` | Document title. |
| `PubDate` | `string` | Publication date. |
| `PartNum` | `string` | Manufacturer identifier or part number. |
| `PdfCreator` | `string` | PDF Creator metadata. |
| `PdfProducer` | `string` | PDF Producer metadata. |
| `PdfVersion` | `string` | PDF format version (e.g. PDF-1.2). |
| `PdfModified` | `string` | PDF modification date. |
| `Collection` | `string` | Collection from which the document was obtained. |
| `Filepath` | `string` | Relative file path within the collection. |
| `PublicUrl` | `string` | URL of a public repository hosting the document. |
| `Flags` | `string` | Flags indicating metadata assigned by the application. |

The `Collection` field identifies the collection associated with the document. It does not necessarily identify the original publisher or creator.

The `PublicUrl` field identifies a repository hosting the document, which may not be its originator.

### Document flags

The `Flags` field currently recognises three flags:

| Flag | Meaning |
|---|---|
| `P` | Part number set by code. |
| `T` | Title set by code. |
| `D` | Publication date set by code. |

Flags can be set and cleared using `SetFlags()` and `ClearFlags()`.

Unrecognised flags are ignored.

## DocumentGroup

`DocumentGroup` represents an electronic document and all known copies of it.

Two copies are considered identical when they have the same valid MD5 checksum. Each copy remains a separate `Document` within the group, retaining its own collection, file path, URL and other metadata.

The structure is:

| Field | Type | Description |
|---|---|---|
| `Md5` | `string` | MD5 checksum identifying the document. |
| `Documents` | `[]Document` | Individual copies of the document. |

### MD5 requirements

An MD5 checksum must be either:
- Empty, indicating that no checksum is available.
- Exactly 32 lowercase hexadecimal characters (`0-9`, `a-f`).

Uppercase hexadecimal characters, invalid characters and incorrect lengths are rejected.

A group can be created with an empty MD5, but it is then a singleton group: no additional documents can be added. Documents without MD5 checksums are not assumed to be identical to one another.

### NewDocumentGroup

```go
group, err := NewDocumentGroup(doc)
```

Creates a new `DocumentGroup` containing the supplied `Document`.

The document's MD5 must be either empty or a valid checksum. An invalid checksum results in an error.

### Add

```go
err := group.Add(doc)
```

Adds another copy of a document to the group.

The document must have a valid MD5 checksum matching the group's MD5. An error is returned if:
- The document has no MD5 checksum.
- The document has an invalid MD5 checksum.
- The document's MD5 does not match the group's MD5.

Consequently, a group created with an empty MD5 cannot accept additional documents.

## Document properties and formats

### DetermineDocumentFormat

```go
format, err := DetermineDocumentFormat(filename)
```

Determines the document format from the filename extension.

The extension is converted to uppercase before being checked against the recognised file types.

Some extensions are normalised to a common format:

| Extension | Result |
|---|---|
| `.HTM` | `HTML` |
| `.JPG` | `JPEG` |
| `.JP2` | `JPEG` |
| `.TIF` | `TIFF` |

The resulting format must also appear in `KnownFileTypes`. An unrecognised extension, or a normalised format that is not in that list, results in `"???"` and an error.

**Note:** `TIFF` is not currently in `KnownFileTypes`, so `.TIF` currently results in `"???"` and an error despite the normalisation shown above.

### DetermineDocumentPropertiesFromPath

```go
doc := DetermineDocumentPropertiesFromPath(path, verbose)
```

Attempts to extract the document format, part number, title and publication date from a file path.

The filename parsing is based on conventions commonly found in technical document repositories for DEC documents. In particular, it assumes that a filename may contain:

- A part number before the first underscore.
- A title, with underscores separating words.
- A publication date after the final underscore.
- A file extension identifying the document format.

Part numbers are validated using `ValidateDecPartNumber()`. If the initial component is not recognised as a valid part number, it is retained as part of the title.

A recognised publication date is removed from the title and stored in `PubDate`.

The function returns a `Document` containing the properties it was able to determine. It does not return an error. If the file format cannot be determined, the document's `Format` is set to `"???"` and a diagnostic is printed to standard output. If `verbose` is true, rejected candidate part numbers are also reported.

## Validation

### ValidateDecPartNumber

```go
valid := ValidateDecPartNumber(partNumber)
```

Checks whether a string matches one of the recognised DEC part-number formats.

The validation supports several families of identifiers, including:
- EK-style identifiers.
- DEC-style identifiers.
- MAINDEC identifiers.
- K-MN identifiers.
- MP printset identifiers.

The comparison is case-insensitive.

Returns `true` if the supplied string matches a recognised format; otherwise returns `false`.

### ValidateDate

```go
date := ValidateDate(dateString)
```

Attempts to interpret a date in one of the supported formats:

| Input format | Example | Returned format |
|---|---|---|
| `YYYY` | `1979` | `1979` |
| `YYYYMM` | `197901` | `1979-01` |
| `mmmYY` | `Jan79` | `1979-01` |

For `YYYY` and `YYYYMM`, the accepted year range is 1960–2023. The month must be between 01 and 12.

For `mmmYY`, the month is an English three-letter abbreviation. Years `00`–`24` are interpreted as 2000–2024; years `25`–`99` are interpreted as 1925–1999.

An empty string is returned if the input cannot be interpreted as a supported date.

## Document identification

### BuildKeyFromDocument

```go
key := BuildKeyFromDocument(doc)
```

Generates a key for identifying a document.

The following fields are considered, in order of preference:

1. MD5 checksum, if available.
2. Part number, with the file extension appended.
3. Title, with the file extension appended.
4. File path, as a final fallback.

The file extension is included with the part number or title to distinguish documents that have the same identifier but different file formats.

### ComparisonString

```go
comparison := ComparisonString(doc)
```

Generates a string from selected document properties for use when comparing and ordering documents.

The fields are concatenated in this order:

1. Collection
2. Title
3. Part number
4. File size
5. File path

This string is intended as a sorting aid, not as a unique document identifier.

## Flags

### SetFlags

```go
SetFlags(&doc, "PT")
```

Adds the specified recognised flags to `Document.Flags`.

Existing flags are retained, and duplicate flags are not added. Unrecognised flags are ignored.

### ClearFlags

```go
ClearFlags(&doc, "P")
```

Removes the specified recognised flags from `Document.Flags`. Unrecognised flags are ignored.

## YAML input and output

The package provides functions for reading and writing YAML files containing either individual documents or groups of documents.

### DocumentsMap

`DocumentsMap` is a map of document identifiers to individual `Document` values.

```go
type DocumentsMap map[string]Document
```

#### ReadDocumentsFromYaml

```go
documents, err := ReadDocumentsFromYaml(filename)
```

Reads a YAML file containing a map of individual documents.

Returns an empty map if the YAML document contains no entries. Returns an error if the file cannot be read or the YAML cannot be unmarshalled.

#### WriteDocumentsToYaml

```go
err := WriteDocumentsToYaml(documents, filename)
```

Writes a map of individual documents to a YAML file.

Entries are sorted using `ComparisonString()` before being written, providing a consistent output order rather than relying on Go map iteration order.

Returns an error if a document cannot be marshalled or the output file cannot be written.

### DocumentGroupsMap

`DocumentGroupsMap` is a map of document identifiers to `DocumentGroup` values.

```go
type DocumentGroupsMap map[string]DocumentGroup
```

The YAML representation uses a sequence of individual documents for each group. The `DocumentGroup` structure itself is not written to YAML.

For example:

```yaml
<md5>:
  - format: PDF
    md5: <md5>
    title: Example document
    filepath: first/location.pdf
  - format: PDF
    md5: <md5>
    title: Example document
    filepath: second/location.pdf
```

Each document retains its own metadata, including its MD5 checksum.

#### ReadDocumentGroupsFromYaml

```go
groups, err := ReadDocumentGroupsFromYaml(filename)
```

Reads a YAML file containing groups of documents.

Each mapping value must be a non-empty sequence of documents. Each group is reconstructed as a `DocumentGroup`, using `NewDocumentGroup()` and `Add()` to validate the MD5 checksums and ensure that all documents in a group have matching checksums.

Returns an empty map if the YAML document contains no entries. Returns an error if the file cannot be read, the YAML cannot be unmarshalled, a group is empty, or a document violates the group invariants.

#### WriteDocumentGroupsToYaml

```go
err := WriteDocumentGroupsToYaml(groups, filename)
```

Writes a map of document groups to a YAML file.

Groups are sorted using the `ComparisonString()` of their first document. The order of documents within each group is preserved.

Before writing, each group is reconstructed and validated. An error is returned if a group is empty, its MD5 is inconsistent with its documents, or a document violates the group invariants. Errors during marshaling or writing are also returned.

### WriteDocumentsMapToOrderedYaml

```go
err := WriteDocumentsMapToOrderedYaml(documentsMap, outputFilename)
```

**Deprecated:** This function is retained for compatibility with existing code. It delegates to `WriteDocumentsToYaml()`.

New code should use `WriteDocumentsToYaml()` instead. This function and its documentation can be removed when compatibility with existing callers is no longer required.

## Testing

Run the package tests from the repository root:

```bash
go test ./internal/document/
```
