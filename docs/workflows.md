# Archive Preparation Workflows

This document describes the intended workflows for preparing local document collections for inclusion in the physical archive.

The workflows are expected to evolve as the tools in this repository are developed and used. In particular, the optical-disc capacity target and some of the metadata-generation steps are provisional.

## 1. Preparing a Local Archive Tree

### 1.1. Prepare individual mini-trees

Documents are initially assembled into individual directory trees (mini-trees).

Each mini-tree will normally have its own `index.csv` in its root directory.

The CSV is generated and maintained using:

`csv/build-index-csv.py`

The script is run repeatedly as files are added to the mini-tree. It discovers new files and updates existing records, while retaining manually curated metadata where appropriate.

The CSV is also supplemented by manual work:

- Add or correct document titles.
- Check and correct publication dates.
- Check and correct part numbers.
- Add other relevant metadata.
- Review the generated records for errors and omissions.

The intention is that each mini-tree has a reasonably complete and checked catalogue before it is included in a larger archive tree.

### Checking file and directory names

Run `filepath-check` against each local tree to identify filenames and directory names that do not comply with the repository's filename rules.

For example:

```bash
go run ./filepath-check \
    --scope local \
    --tree-root /path/to/mini-tree
```

The check also reports duplicate document filenames as warnings. These are worth reviewing, although identical filenames in different directories are not necessarily an error.

The utility does not modify the tree. Rename-script generation is planned for a later version.

Run the check again after making any manual corrections.

### 1.2. Assemble the main archive tree

Once the mini-trees are ready, assemble the main archive tree by combining as many mini-trees as will fit on the intended optical medium.

The initial target is approximately **4.3 GB**. This is provisional and will be adjusted after testing actual DVD-writing capacity under Linux.

The original directory structure of each mini-tree should be retained when it is incorporated into the main tree.

### 1.3. Generate the consolidated CSV index

Generate a consolidated `metadata/index.csv` for the main archive tree.

This is the main catalogue for the archive volume. It brings together the document records from the individual mini-trees.

The consolidated index should be checked to ensure that:

- All expected documents are represented.
- File paths refer to their locations in the assembled main tree.
- Curated metadata from the mini-tree indexes has been retained.
- Collection information identifies the final archive volume where appropriate (for example, `local:DEC_0044` rather than `local-pending`).

Once the consolidated index has been generated and checked, remove the individual `index.csv` files from the mini-trees. They are useful during preparation but are not required in the final archive tree.

### 1.4. Generate the remaining metadata

Generate the other archive metadata files:

- `index.htm`
- `index.txt`
- `index.pdf`

Ensure that `00-notes.txt`, if present, is placed in the `metadata/` directory, not in the root of the archive tree.

Check that the generated metadata is consistent with the consolidated CSV index and the actual contents of the archive.

### 1.5. Final validation

Run `local-archive-check` against the assembled archive tree.

Resolve any errors or warnings that require attention before finalising the archive.

The final checks should establish that:

- The archive tree contains the expected files.
- Catalogue entries correspond to files in the archive.
- Metadata files are present in their intended locations.
- There are no unintended intermediate or preparation files.
- The archive is ready to be written to the intended optical medium.

The archive should only be considered ready once the final validation has completed satisfactorily.

## 2. Finding Files That Are Locally Unique

**Status: TBD**

This workflow will describe how to identify documents in the local archive that are not already available in the remote collections.

It will cover:

- The local and remote YAML inputs.
- The matching strictness options.
- How MD5 checksums, paths, part numbers and titles are compared.
- How the resulting list of locally unique documents is used.

Details to be added once the workflow has been fully established.
