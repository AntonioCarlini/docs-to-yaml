# indexcsv

## Overview

The `indexcsv` package provides functions for reading and writing CSV indexes of electronic documents.

It converts between the project's `Document` type and a CSV format used to catalogue documents and their locations.

The package provides functions for:

- Writing a slice of `Document` values to a CSV file.
- Reading a CSV file and reconstructing a map of `Document` values.
- Converting individual documents to CSV records.

The package uses the `Document` type from `internal/document`.

## CSV format

The CSV file begins with a header record containing the following fields:

| Field | Description |
|---|---|
| `Record` | Record type. Document records use `Doc`. |
| `Title` | Document title. |
| `File` | Relative file path within the collection. |
| `URL` | Public URL of the document, if available. |
| `Date` | Publication date. |
| `Part Number` | Manufacturer identifier or part number. |
| `MD5 Checksum` | MD5 checksum of the document. |
| `Options` | Additional document properties. |

### Document records

Each document is represented by a record whose first field is `Doc`.

The fields are derived from the corresponding `Document` members:

| CSV field | `Document` member |
|---|---|
| `Title` | `Title` |
| `File` | `Filepath` |
| `URL` | `PublicUrl` |
| `Date` | `PubDate` |
| `Part Number` | `PartNum` |
| `MD5 Checksum` | `Md5` |

The `Options` field currently supports the following option:

| Option | `Document` member |
|---|---|
| `collection` | `Collection` |

The collection option is represented as `collection=value`, enclosed in single quotes. For example:

```text
'collection=DEC_0001'
```

The CSV writer uses Go's standard CSV package, so fields containing commas, quotation marks or newlines are correctly escaped.

## Writing CSV files

### WriteDocumentsToCsv

```go
err := WriteDocumentsToCsv(documents, filePath)
```

Writes a slice of `Document` values to a CSV file.

The output consists of:

1. A header record.
2. One `Doc` record for each document in the supplied slice.

The order of the records is the same as the order of the documents in the slice.

Each document is written independently. Documents representing copies of the same underlying document at different locations therefore produce separate CSV records.

The output file is created or truncated if it already exists.

An error is returned if the file cannot be created or if writing, flushing or closing the CSV file fails.

## Reading CSV files

### ReadDocumentsFromCsv

```go
documents, err := ReadDocumentsFromCsv(filePath)
```

Reads a CSV file and returns a map of `Document` values, indexed using `document.BuildKeyFromDocument()`.

Only records whose first field is `Doc` are processed. Other record types are ignored.

For each document record:

- The document metadata is reconstructed from the CSV fields.
- The document format is determined from the file path using `document.DetermineDocumentFormat()`.
- The `collection` option is extracted from the `Options` field.
- A map key is generated using `document.BuildKeyFromDocument()`.

A document record must contain at least eight fields. An incomplete record or an unrecognised document format results in an error.

The reader does not require every CSV record to have the same number of fields, allowing other record types or additional fields to be present.

If multiple records produce the same document key, a later record replaces the earlier entry in the returned map.

An error is returned if the file cannot be read or the CSV data cannot be parsed.

## Conversion

### ConvertDocumentToCsv

```go
record := ConvertDocumentToCsv(doc)
```

Converts a `Document` into a CSV record represented as a slice of strings.

The returned record contains the eight fields described above, including the fixed record type `Doc` and the collection option.

### CsvHeadings

```go
headings := CsvHeadings()
```

Returns the CSV header fields.

## Testing

Run the package tests from the repository root:

```bash
go test ./internal/indexcsv/
```
