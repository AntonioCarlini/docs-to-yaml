#!/usr/bin/env python3
"""Build or update a local document index CSV."""

import argparse
import csv
import hashlib
import io
import os
import re
import stat
import sys
import tempfile
from pathlib import Path


CSV_HEADER = [
    "Record",
    "Title",
    "File",
    "URL",
    "Date",
    "Part Number",
    "MD5 Checksum",
    "Options",
]

METADATA_FILENAMES = {
    "index.csv",
    "index.yaml",
    "index.html",
    "index.htm",
    "index.txt",
    "index.pdf",
    "md5sums",
}

MD5_PATTERN = re.compile(r"^[0-9a-fA-F]{32}$")

PART_NUMBER_PATTERNS = [
    re.compile(
        r"[A-Za-z]{2}-[A-Za-z0-9]{5}[-.][A-Za-z0-9]{2}"
        r"(?:[-.][A-Za-z0-9]{3})?"
    ),
    re.compile(r"MP[0-9]{3,5}"),
]

MONTHS = {
    "jan": "01",
    "feb": "02",
    "mar": "03",
    "apr": "04",
    "may": "05",
    "jun": "06",
    "jul": "07",
    "aug": "08",
    "sep": "09",
    "oct": "10",
    "nov": "11",
    "dec": "12",
}


def log(message):
    print(message, file=sys.stderr)


def info(message, verbose):
    if verbose:
        log(f"INFO: {message}")


def debug(message, very_verbose):
    if very_verbose:
        log(f"DEBUG: {message}")


def warn(message):
    log(f"WARNING: {message}")


def find_part_number(filename):
    """Find the first recognised part number in a filename."""
    for pattern in PART_NUMBER_PATTERNS:
        match = pattern.search(filename)
        if match:
            return match.group(0).upper()

    return ""


def find_date(filename):
    """Extract a date in YYYY or YYYY-MM format from a filename."""
    match = re.search(
        r"([A-Za-z]{3})([0-9]{2}|[0-9]{4})(?=\.)",
        filename,
    )

    if not match:
        return "", ""

    month_name = match.group(1).lower()
    year = match.group(2)

    if month_name not in MONTHS:
        return "", ""

    if len(year) == 2:
        year = ("19" if int(year) > 57 else "20") + year

    return f"{year}-{MONTHS[month_name]}", match.group(0)


def derive_metadata(filename):
    """Derive title, date and part number from a filename."""
    part_number = find_part_number(filename)
    date, date_token = find_date(filename)

    title = Path(filename).stem

    if part_number:
        title = title.replace(part_number, "", 1)

    if date_token:
        title = title.replace(date_token, "", 1)

    title = title.replace("_", " ")
    title = " ".join(title.split()).strip()

    return title, date, part_number


def calculate_md5_checksum(filename):
    """Calculate a file's MD5 checksum using bounded memory."""
    md5_hash = hashlib.md5()

    with open(filename, "rb") as file_handle:
        for block in iter(lambda: file_handle.read(65536), b""):
            md5_hash.update(block)

    return md5_hash.hexdigest()


def normalise_relative_path(filename):
    """Normalise a CSV file path for matching against scanned files."""
    return filename.replace("\\", "/").lstrip("./")


def read_index_csv(csv_filename, very_verbose):
    """Read and validate an existing index CSV."""
    records = []

    if not csv_filename.exists():
        debug(f"No existing CSV: {csv_filename}", very_verbose)
        return records

    debug(f"Reading CSV: {csv_filename}", very_verbose)

    try:
        with csv_filename.open(
            mode="r",
            newline="",
            encoding="utf-8",
        ) as infile:
            reader = csv.reader(infile, strict=True)

            try:
                header = next(reader)
            except StopIteration:
                raise ValueError("CSV is empty")

            if header != CSV_HEADER:
                raise ValueError(
                    f"Unexpected CSV header: {header!r}"
                )

            for row in reader:
                line_number = reader.line_num

                if not row:
                    debug(
                        f"Ignoring empty CSV row at line {line_number}",
                        very_verbose,
                    )
                    continue

                if len(row) != len(CSV_HEADER):
                    raise ValueError(
                        f"Line {line_number}: expected "
                        f"{len(CSV_HEADER)} columns, found {len(row)}"
                    )

                records.append(row)

                debug(
                    f"Read CSV line {line_number}: {row!r}",
                    very_verbose,
                )

    except (OSError, UnicodeError, csv.Error, ValueError) as error:
        raise ValueError(
            f"Cannot read {csv_filename}: {error}"
        ) from error

    return records


def scan_directory_tree(tree_root, very_verbose):
    """Find document files beneath the supplied root directory."""
    discovered_files = []

    for root, dirs, filenames in os.walk(tree_root):
        dirs.sort()
        filenames.sort()

        for filename in filenames:
            if filename.casefold() in METADATA_FILENAMES:
                warn(
                    f"Skipping metadata file: "
                    f"{Path(root, filename).relative_to(tree_root)}"
                )
                continue

            full_path = Path(root, filename)
            relative_path = full_path.relative_to(tree_root).as_posix()

            discovered_files.append((relative_path, full_path))

            debug(f"Found file: {relative_path}", very_verbose)

    return discovered_files


def build_record(relative_path, full_path, md5sum, very_verbose):
    """Create a new document record using filename-derived metadata."""
    title, date, part_number = derive_metadata(
        Path(relative_path).name
    )

    checksum = ""

    if md5sum in ("generate", "force"):
        checksum = calculate_md5_checksum(full_path)

    record = [
        "Doc",
        title,
        relative_path,
        "",
        date,
        part_number,
        checksum,
        "'collection=local-pending'",
    ]

    debug(f"Created record: {record!r}", very_verbose)

    return record


def update_record(record, relative_path, full_path, md5sum, verbose):
    """Update missing metadata fields without overwriting curated values."""
    changed = False

    if record[2] != relative_path:
        info(
            f"Updated file path: {record[2]} -> {relative_path}",
            verbose,
        )
        record[2] = relative_path
        changed = True

    derived_title, derived_date, derived_part_number = derive_metadata(
        Path(relative_path).name
    )

    for field_index, derived_value, field_name in (
        (1, derived_title, "title"),
        (4, derived_date, "date"),
        (5, derived_part_number, "part number"),
    ):
        if not record[field_index] and derived_value:
            record[field_index] = derived_value
            info(
                f"Filled missing {field_name}: "
                f"{relative_path} -> {derived_value}",
                verbose,
            )
            changed = True

    existing_md5 = record[6]

    if md5sum == "generate":
        if not MD5_PATTERN.fullmatch(existing_md5):
            calculated_md5 = calculate_md5_checksum(full_path)

            if existing_md5:
                warn(
                    f"Replacing invalid MD5 for {relative_path}: "
                    f"{existing_md5!r}"
                )

            record[6] = calculated_md5
            info(f"Generated MD5: {relative_path}", verbose)
            changed = True

    elif md5sum == "force":
        calculated_md5 = calculate_md5_checksum(full_path)

        if existing_md5.lower() != calculated_md5:
            if existing_md5:
                warn(
                    f"Replacing existing MD5 for {relative_path}: "
                    f"{existing_md5} -> {calculated_md5}"
                )

            record[6] = calculated_md5
            info(f"Recalculated MD5: {relative_path}", verbose)
            changed = True

    if changed:
        info(f"Updated record: {relative_path}", verbose)

    return changed


def write_index_csv(csv_filename, records, very_verbose, write):
    output = io.StringIO(newline="")
    writer = csv.writer(output, lineterminator="\n")

    writer.writerow(CSV_HEADER)
    writer.writerows(records)

    content = output.getvalue()
    content_bytes = content.encode("utf-8")

    if csv_filename.exists():
        try:
            if csv_filename.read_bytes() == content_bytes:
                debug("CSV is unchanged; not rewriting it", very_verbose)
                return
        except OSError:
            pass

    if not write:
        log(f"DRY RUN: would write CSV: {csv_filename}")
        return

    if csv_filename.exists():
        try:
            mode = csv_filename.stat().st_mode
        except OSError as error:
            log(f"ERROR: Cannot inspect CSV permissions: {error}")
            return

        write_bits = stat.S_IWUSR | stat.S_IWGRP | stat.S_IWOTH
        if not mode & write_bits:
            log(f"ERROR: CSV is read-only: {csv_filename}")
            return
        
    if csv_filename.exists():
        original_mode = stat.S_IMODE(csv_filename.stat().st_mode)

    temp_filename = None

    try:
        with tempfile.NamedTemporaryFile(
            mode="w",
            newline="",
            encoding="utf-8",
            dir=csv_filename.parent,
            prefix=f".{csv_filename.name}.",
            suffix=".tmp",
            delete=False,
        ) as outfile:
            temp_filename = Path(outfile.name)
            outfile.write(content)

        if original_mode is not None:
            os.chmod(temp_filename, original_mode)

        os.replace(temp_filename, csv_filename)

    finally:
        if temp_filename is not None and temp_filename.exists():
            temp_filename.unlink()

    log(f"Wrote CSV: {csv_filename}")


def process_local_tree(tree_root, md5sum, verbose, very_verbose, write):
    """Build or update the index CSV for a local directory tree."""
    csv_filename = tree_root / "index.csv"

    records = read_index_csv(csv_filename, very_verbose)
    discovered_files = scan_directory_tree(tree_root, very_verbose)

    records_by_path = {}
    accounted_records = set()

    for index, record in enumerate(records):
        if record[0] != "Doc":
            debug(
                f"Preserving non-Doc record: {record!r}",
                very_verbose,
            )
            continue

        if not record[2]:
            warn(f"Doc record has no File value: {record!r}")
            continue

        relative_path = normalise_relative_path(record[2])

        if relative_path in records_by_path:
            warn(f"Duplicate CSV File entry: {relative_path}")
        else:
            records_by_path[relative_path] = index

    discovered_basenames = {}

    for relative_path, full_path in discovered_files:
        discovered_basenames.setdefault(
            Path(relative_path).name,
            [],
        ).append((relative_path, full_path))

    for relative_path, full_path in discovered_files:
        record_index = records_by_path.get(relative_path)

        # Support existing flat CSV entries when a file has since
        # been placed in a unique subdirectory.
        if record_index is None and "/" in relative_path:
            basename = Path(relative_path).name
            basename_matches = discovered_basenames.get(
                basename,
                [],
            )

            if len(basename_matches) == 1:
                record_index = records_by_path.get(basename)

        if record_index is not None:
            accounted_records.add(record_index)
            record = records[record_index]

            debug(f"Matched CSV record: {relative_path}", very_verbose)

            update_record(
                record,
                relative_path,
                full_path,
                md5sum,
                verbose,
            )
        else:
            record = build_record(
                relative_path,
                full_path,
                md5sum,
                very_verbose,
            )

            records.append(record)
            accounted_records.add(len(records) - 1)
            info(f"Added record: {relative_path}", verbose)

    for index, record in enumerate(records):
        if record[0] != "Doc" or index in accounted_records:
            continue

        if not record[2]:
            continue

        relative_path = normalise_relative_path(record[2])

        warn(
            f"File not found; retaining CSV record: {relative_path}"
        )

    write_index_csv(csv_filename, records, very_verbose, write)


def main():
    parser = argparse.ArgumentParser(
        description="Build or update a local document index CSV."
    )

    parser.add_argument(
        "--tree-root",
        required=True,
        type=Path,
        help="root directory of the local document tree",
    )

    parser.add_argument(
        "--scope",
        choices=("local",),
        default="local",
        help="indexing scope (archive scope will be added later)",
    )

    parser.add_argument(
        "--md5sum",
        choices=("none", "generate", "force"),
        default="none",
        help="MD5 handling: none, generate missing/invalid checksums, "
             "or force recalculation",
    )

    parser.add_argument(
        "--verbose",
        action="store_true",
        help="show record additions and updates",
    )

    parser.add_argument(
        "--vv",
        "--very-verbose",
        dest="very_verbose",
        action="store_true",
        help="show detailed diagnostic output",
    )

    parser.add_argument(
        "--write",
        action="store_true",
        help="write changes to index.csv (default is dry-run)",
    )
    
    args = parser.parse_args()

    tree_root = args.tree_root.expanduser().resolve()

    if not tree_root.is_dir():
        parser.error(f"Not a directory: {tree_root}")

    try:
        process_local_tree(
            tree_root,
            args.md5sum,
            args.verbose or args.very_verbose,
            args.very_verbose,
            args.write
        )
    except (OSError, ValueError) as error:
        log(f"ERROR: {error}")
        sys.exit(1)


if __name__ == "__main__":
    main()
