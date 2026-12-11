
This repository holds a number of programs (mostly in Go) to help me manage the electronic documents that I have locally.

This currently covers the collection of computer-related manuals, mostly produced by manufacturers such as DEC. It currently does not cover other documents, such as e-book and magazines which may have been acquired from the internet, although this position may change in the future.

## Overview ##

| Directory                      | Notes
|--------------------------------|-------------------------------------------------------------------------------------------|
| bin/                           | output files
| bitsavers-to-yaml/             | produces bin/bitsavers.yaml, describing documents on bitsavers
| cache/                         | ?
| csv/                           | ?
| data/                          | input files
| file-tree-to-yaml/             | ?
| filepath-check/                | checks filenames and directory names in a file tree |
| find-locally-unique/           | Identifies local documents that are not present in the supplied remote indexes.           |
| first-pass/                    | ?
| internal/                      | internal go helpers
| local-archive-to-yaml/         | ?
| manx-to-yaml/                  | produces bin/manx.yaml, describing historic data from manx
| process-digital-SOC/           | helpers to produce CSV files for SOC files found on www.digital.com via archive.org
| vaxhaven-to-yaml/              | produces bin/vaxhaven.yaml, describing documents on vaxhaven

## Infrastructure Files ##

### Inputs ###

_cache/filesize.store_ is a YAML file that lists URL or local file path against filesize. It is intended to act as a cache of file size data that would otherwise have to be read from either a local filesystem or from a website.

_cache/md5.store_ is a YAML file that lists URL or local file path against that file's MD5 checksum. It is intended to act as a cache of MD5 checksums and speeds up processing by avoiding re-computing MD5 checksums unless absolutely necessary.

_data/bitsavers-IndexByDate.txt_ is taken unchanged from https://bitsavers.org/pdf/IndexByDate.txt (or any official mirror). It should be re-fetched whenever significant new data is available.

_data/VaxHaven.txt_ is a of manually concatenated web pages from the www.vaxhaven.com website. The intention is to parse this accumulated HTML data to produce a list of documents found on that website.

### Outputs ###

_bin/bitsavers.yaml_ is a collection of YAML that describes documents found on the bitsavers website.

_bin/vaxhaven.yaml_ is a collection of YAML that describes documents found on the www.vaxhaven.com website.

_bin/all-docs.csv_ is a combined CSV index.

## Workflows

- [Archive Preparation Workflows](docs/workflows.md) — preparing local document trees and assembling archive volumes.

## CSV Format

The format of the CSV document indexes used by this repository is described in [INDEX-CSV.md](INDEX-CSV.md).

## YAML Producers ##

### bitsavers-to-yaml

This program produces a YAML file that describes each DEC-related document found on http://www.bitsavers.org.

It takes a copy of _data/bitsavers-IndexByDate.txt_ that has been downloaded from bitsavers, along with a file that supplies the MD5 sums for many of those files and produces _bin/bitsavers.yaml_, a YAML file that describes the relevant documents.

Output conforms to the [Document Index YAML Format](https://docs/document-index-yaml.md).

### file-tree-to-yaml

Generates a YAML file that describes all files under a specific root. This should help automate producing new archive discs.

### local-archive-to-yaml

This program examines a specified set of directories that contain copies of CD-R and DVR-R copies or images that contain relevant manuals that I have collected over the years and builds up some YAML files describing the contents.
The intention is to combine this with other YAML data about various sites on the internet to help me find scans I have that are not available on any of the internet repositories that currently exist.

Output conforms to the [Document Index YAML Format](https://docs/document-index-yaml.md).

### manx-to-yaml

This program takes a cut-down portion of the SQL dump of the manx (a catalogue of computer manuals) database from 2010 and turns it into a YAML file describing the relevant parts of each entry. Since I managed to obtain a more up to date source of bitsavers MD5 checksums, this programme is less likely to be useful. It will still produce a set of older MD5 checksums which might be useful in verifying that some of the files I have match older versions that were available on bitsavers in the past.

Output conforms to the [Document Index YAML Format](https://docs/document-index-yaml.md).

### vaxhaven-to-yaml ###

This program produces a YAML file that describes each document found on http://www.vaxhaven.com.

It reads _data/VaxHaven.txt_, processes it and outputs _bin/vaxhaven.yaml_.  
_cache/filesize.store_ may be updated.  
_cache/md5.store_ neither used nor updated.

Output conforms to the [Document Index YAML Format](https://docs/document-index-yaml.md).

### yaml-to-csv ###

This program combines one or more YAML document indexes and produces a CSV index.

Each YAML file contains groups of documents and conforms to the [Document Index YAML Format](https://docs/document-index-yaml.md). A group can contain multiple copies of the same document at different locations. The CSV output contains one record for each distinct location.

When the same location appears in more than one input index, only the first occurrence is retained. This allows overlapping indexes, such as Bitsavers and Manx, to be combined without duplicating locations.

### find-locally-unique

This program identifies documents in local archives that are not present in one or more remote document indexes.

It takes one or more local YAML indexes and one or more remote YAML indexes, and produces an optional YAML index containing the documents considered locally unique. All input and output files conform to the [Document Index YAML Format](https://docs/document-index-yaml.md).

Matching behaviour is controlled by `--matching-strictness`:

| Mode | Matching criteria |
|---|---|
| `md5` | Excludes documents with an MD5 checksum matching a remote document. |
| `normal` | Also excludes documents whose filepath indicates that they originated from a recognised internet repository. This is the default. |
| `loose` | Also excludes documents whose normalised part number and title both match a remote document. |
| `very-loose` | Also excludes documents whose normalised part number or title matches a remote document. |

Part numbers are compared case-insensitively, ignoring hyphens, periods and whitespace. Titles are compared case-insensitively without other normalisation.

Every local document must have an MD5 checksum. Documents without one are reported and processing is aborted. Remote documents may have no MD5 checksum.

Example:

```bash
bin/find-locally-unique \
  --local bin/local-archive.yaml \
  --remote bin/bitsavers.yaml \
  --remote bin/vaxhaven.yaml \
  --remote bin/manx.yaml \
  --matching-strictness normal \
  --verbose \
  --yaml bin/locally-unique.yaml
```

## File Tree Utilities

### filepath-check

Checks filenames and directory names throughout a specified file tree, using the shared validation rules in `internal/validate`.

The utility supports two scopes:

- `local`: checks a local document tree.
- `archive`: checks an archive tree.

It also reports duplicate document filenames as warnings. Metadata files are excluded from this duplicate-filename check.

The utility is read-only. CSV/YAML metadata validation and optional rename-script generation are planned for subsequent development.


## Internal Libraries

The `internal/` directory contains shared Go packages used by the applications in this repository.

| Package | Description |
|---|---|
| `internal/cachecheck` | Validates the MD5 and file-size cache stores and reports potential issues. See [internal/cachecheck/README.md](internal/cachecheck/README.md) for details. |
| `internal/document` | Provides the `Document` type and functions for document metadata, format detection, validation, identification and YAML output. See [internal/document/README.md](internal/document/README.md) for details. |
| `internal/indexcsv` | Reads and writes CSV document indexes, converting between CSV records and the project's `Document` type. See [internal/indexcsv/README.md](internal/indexcsv/README.md) for details. |
| `internal/pdfmetadata` | Extracts selected PDF metadata using ExifTool. See [internal/pdfmetadata/README.md](internal/pdfmetadata/README.md) for details. |
| `internal/persistentstore` | Provides a generic persistent key/value store, loading data from and saving data to YAML files. Used to maintain information such as MD5 checksums and file sizes between executions. See [internal/persistentstore/README.md](internal/persistentstore/README.md) for details. |
| `internal\validate` | Provides various common validation functions, such as checks on filenames. See [internal/validate/README.md](internal/validate/README.md) for details. |

