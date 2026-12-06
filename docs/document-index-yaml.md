# Document Index YAML Format

## Overview

The document index YAML format is the common interchange format used by the document-indexing tools in the `docs-to-yaml` project.

It represents documents and their known copies across local collections and online repositories.

All YAML producers should generate this format, and all consumers should accept it.

## Structure

A document index is a YAML mapping of document identifiers to sequences of `Document` records.

Each mapping entry represents one document group. The sequence contains the individual copies of that document, each retaining its own metadata and location.

The mapping key is normally the MD5 checksum of the document. Where no MD5 is available, an alternative key is used to identify a singleton group.

For example:

```yaml
0123456789abcdef0123456789abcdef:
  - format: PDF
    md5: 0123456789abcdef0123456789abcdef
    title: Example document
    collection: bitsavers
    filepath: dec/example/manual.pdf
    publicurl: http://bitsavers.org/pdf/dec/example/manual.pdf
  - format: PDF
    md5: 0123456789abcdef0123456789abcdef
    title: Example document
    collection: local:DEC_0042
    filepath: file:///DEC_0042/dec/example/manual.pdf
```

In this example, the same document is available from Bitsavers and from a local archive.

Each location is represented by a separate `Document` record.

## Document groups

Documents with the same valid MD5 checksum are considered identical and belong to the same group.

Each copy retains its own metadata, including:

- Collection
- Filepath
- Public URL
- File size
- PDF metadata

Documents without an MD5 checksum cannot be reliably grouped with other documents. They are represented as singleton groups.

The group key is an index identifier, not necessarily a document property. Consumers should use the `md5` field when performing checksum comparisons rather than assuming that every mapping key is an MD5 checksum.

## Document fields

The document record contains the following metadata:

| Field | Description |
|---|---|
| `format` | File format, such as PDF or TXT. |
| `size` | File size in bytes. |
| `md5` | MD5 checksum, if available. |
| `title` | Document title. |
| `pubdate` | Publication date. |
| `partnum` | Manufacturer identifier or part number. |
| `pdfcreator` | PDF Creator metadata. |
| `pdfproducer` | PDF Producer metadata. |
| `pdfversion` | PDF format version. |
| `pdfmodified` | PDF modification date. |
| `collection` | Collection containing the document. |
| `filepath` | Path identifying the document within its collection. |
| `publicurl` | Public URL of the document, if available. |
| `flags` | Flags indicating metadata assigned by the application. |

See [internal/document/README.md](../internal/document/README.md) for further details of the `Document` structure and its fields.

## Collections and locations

The `collection` field identifies the collection containing a document.

Examples include:

- `bitsavers`
- `vaxhaven`
- `manx`
- `local:DEC_0042`

The collection does not necessarily identify the original publisher or creator.

The `filepath` field identifies the document's location within the collection.

For local documents, this is typically a `file://` URL identifying the archive volume and path.

For online repositories, the filepath is generally a repository-relative path.

The `publicurl` field identifies an externally accessible URL, where one is available.

## MD5 checksums

MD5 checksums are used to identify identical document content.

A valid MD5 checksum consists of exactly 32 lowercase hexadecimal characters (`0-9`, `a-f`).

An empty checksum indicates that no checksum is available.

Documents without checksums must not be assumed to be identical, even if their titles or part numbers match.

## Reading and writing

The `internal/document` package provides the common functions for reading and writing document indexes:

- `ReadDocumentGroupsFromYaml`
- `WriteDocumentGroupsToYaml`

These functions operate on `DocumentGroupsMap` values and validate document groups when reading or writing.

Producers and consumers should use these shared functions rather than implementing their own YAML serialisation.

## Related documentation

- [Document package](../internal/document/README.md)
- [Project README](../README.md)

