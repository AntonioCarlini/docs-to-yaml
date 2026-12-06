# PDF Metadata

## Overview

The `pdfmetadata` package extracts selected metadata fields from PDF files using [ExifTool](https://exiftool.org/).

The package provides a common representation of the metadata and functions for extracting it from either a normal filesystem path or a file contained in a Go `fs.FS` filesystem.

## Metadata fields

The `PdfMetadata` structure contains four fields:

| Field | ExifTool field | Description |
|---|---|---|
| `Creator` | `Creator` | Application or person that created the document |
| `Producer` | `Producer` | Software used to produce the PDF |
| `Format` | `PDFVersion` | PDF version, formatted as a string |
| `Modified` | `ModifyDate` | PDF modification date |

Fields that are not present in the PDF are left empty.

## Extraction functions

### ExtractPdfMetadata

```go
metadata := ExtractPdfMetadata(filename)
```

Extracts metadata from a PDF identified by its filesystem path.

### ExtractPdfMetadataFromFS

```go
metadata := ExtractPdfMetadataFromFS(fsys, filename)
```

Extracts metadata from a PDF accessed through a Go `fs.FS` filesystem.

The file is read into memory and written to a temporary file because ExifTool operates on filesystem paths. The temporary file is removed after extraction.

This allows the package to process PDFs from filesystems that do not expose ordinary operating-system paths, such as ISO images.

## Metadata parsing

ExifTool's output is processed by an internal helper, `parseExifOutput()`.

Entries reporting errors are ignored. Recognised metadata fields are copied into `PdfMetadata`; unrecognised fields are ignored.

PDF version numbers are converted to strings, with trailing zeroes removed.

## Dependencies

The package requires the ExifTool application to be installed and available to the `go-exiftool` library.

It uses:

- [go-exiftool](https://github.com/barasher/go-exiftool)

## Testing

Run the package tests from the repository root:

```bash
go test ./internal/pdfmetadata/
```

The tests cover metadata parsing, missing fields, multiple metadata entries, error handling and PDF version formatting. Filesystem extraction tests cover read failures and basic successful file access.
