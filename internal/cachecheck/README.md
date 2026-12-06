# Cache Check

## Overview

The `cachecheck` package reads and validates the MD5 and file-size cache stores used by the documentation indexing tools.

It reports malformed entries, invalid keys and values, duplicate MD5 checksums, and zero-sized files. It does not modify either cache file.

## Cache formats

The package checks two YAML stores.

### MD5 store

Each entry maps a key to an MD5 checksum.

Keys can be:

- HTTP or HTTPS URLs.
- Local archive paths, in the form `VOLUME//relative/path`, optionally including a four-digit year suffix on the volume name.

MD5 checksums must contain 32 hexadecimal characters. Valid checksums are normalised to lowercase.

### File-size store

Each entry maps an HTTP or HTTPS URL to a file size.

File sizes must be non-negative integers. Quoted numbers and floating-point values are not accepted as integers.

## Checking levels

The `Check` function accepts a checking level from 1 to 3.

| Level | Checks |
|---|---|
| 1 | Reads both stores and validates their entries. |
| 2 | Adds duplicate MD5 detection. Groups whose entries have matching normalised filenames are suppressed. |
| 3 | Adds zero-sized file detection. Duplicate MD5 groups are reported even when their filenames match. |

Duplicate filenames are compared after normalisation: the comparison is case-insensitive, ignores the file extension, and removes characters other than letters and digits.

The result includes the number of valid entries loaded from each store, the number of suppressed duplicate groups, and a list of issues.

## Issues

Each `Issue` contains:

- `Level`: the checking level associated with the issue.
- `Kind`: a short identifier for the type of issue.
- `Message`: a descriptive diagnostic message.

Level 1 issues indicate invalid or unreadable cache data. Higher-level issues identify potential duplicate documents or zero-sized files.

## Usage

```go
result := cachecheck.Check(
    "cache/md5.store",
    "cache/filesize.store",
    2,
)
```

The caller is responsible for displaying or otherwise processing the returned issues.

## Command-line tool

The repository includes the `cache-check` command, which uses this package.

```sh
cache-check --md5 cache/md5.store --filesize cache/filesize.store --level 2
```

The command defaults to the two cache paths shown above and checking level 1.

Level 1 issues cause the command to exit with status 1. Higher-level diagnostic issues are reported but do not affect the exit status.

## Testing

Run the package tests from the repository root:

```sh
go test ./internal/cachecheck/
```

The tests cover store loading and validation, key formats, integer conversion, duplicate MD5 detection, filename normalisation, zero-sized files, and all three checking levels.
