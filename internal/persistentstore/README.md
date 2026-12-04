# Persistent Store

## Overview

The `persistentstore` package provides a generic persistent map. It maintains key/value pairs in memory and can load them from, and save them to, a YAML file.

The package is intended to provide a simple way for different parts of the application to retain information between executions.

The store is generic:
- The key must be a comparable Go type.
- The stored value can be any Go type.

The store tracks whether its contents have been modified. Changes are only written to disk when the store is active and marked as dirty.

## Current uses

The package currently handles two persistent stores:

| Store | Key | Value |
|---|---|---|
| `md5.store` | File path or URL (`string`) | MD5 checksum (`string`) |
| `filesize.store` | File path or URL (`string`) | File size in bytes (`int64`) |

### md5.store

The MD5 store maps a file path or URL to its MD5 checksum.

For example:

```yaml
http://bitsavers.org/pdf/dec/pdp10/manual.pdf: 0123456789abcdef0123456789abcdef
LOCAL_0001//dec/manuals/manual.pdf: abcdef0123456789abcdef0123456789
```

The key identifies a particular file location. The value is the MD5 checksum of the file at that location.

Different paths can legitimately have the same MD5 checksum. This indicates that identical file contents are available at multiple locations.

The store is implemented as:

```go
persistentstore.Store[string, string]
```

### filesize.store

The file-size store maps a file path or URL to the size of the corresponding file, in bytes.

For example:

```yaml
https://example.org/manual.pdf: 1234567
LOCAL_0001//dec/manuals/manual.pdf: 1234567
```

The key identifies a particular file location. The value is the file size in bytes.

The store is implemented as:

```go
persistentstore.Store[string, int64]
```

## Using the persistent store

The examples below use the MD5 store. The file-size store follows exactly the same pattern, with `int64` values instead of `string` values.

### Initialising a store

Create a store instance and call `Init()`.

```go
md5StoreInstantiation := persistentstore.Store[string, string]{}

md5Store, err := md5StoreInstantiation.Init(
    "cache/md5.store",
    false,
    false,
)
if err != nil {
    log.Fatal(err)
}
```

The arguments to `Init()` are:

1. Filename of the persistent store.
2. Whether to create the file if it does not exist.
3. Whether to enable verbose output.

The returned store is a pointer to the initialised store.

`Init()` loads the existing YAML data into memory. If the filename is empty, the store is not activated.

### Looking up a value

Use `Lookup()` to retrieve the value associated with a key.

```go
md5, found := md5Store.Lookup(filename)

if found {
    fmt.Println("MD5:", md5)
} else {
    fmt.Println("No MD5 found")
}
```

`Lookup()` returns the stored value and a boolean indicating whether the key exists.

### Adding or updating a value

Use `Update()` to add a new entry or replace an existing entry.

```go
md5Store.Update(filename, md5Checksum)
```

`Update()` marks the store as dirty, indicating that its contents have changed and should be saved.

It updates the entry even if the key already exists.

### Deleting an entry

There is currently no dedicated delete method.

Since the underlying map is exported, an entry can be deleted directly:

```go
delete(md5Store.Data, filename)
md5Store.Dirty = true
```

Setting `Dirty` is essential. Without it, the deletion will not be written to disk by `Save()`.

### Saving the store

Use `Save()` to write modified data back to the YAML file.

```go
md5Store.Save("cache/md5.store")
```

The store is only written if:
- It is active.
- It has been marked as dirty.

Unmodified stores are not written.

## File-size store example

The file-size store uses the same operations, but stores `int64` values.

### Initialising

```go
fileSizeStoreInstantiation := persistentstore.Store[string, int64]{}

fileSizeStore, err := fileSizeStoreInstantiation.Init(
    "cache/filesize.store",
    false,
    false,
)
if err != nil {
    log.Fatal(err)
}
```

### Looking up a file size

```go
fileSize, found := fileSizeStore.Lookup(filename)

if found {
    fmt.Println("File size:", fileSize)
} else {
    fmt.Println("No file size found")
}
```

### Adding or updating a file size

```go
fileSizeStore.Update(filename, fileSize)
```

### Deleting an entry

```go
delete(fileSizeStore.Data, filename)
fileSizeStore.Dirty = true
```

### Saving the store

```go
fileSizeStore.Save("cache/filesize.store")
```

## Testing

Run the package tests from the repository root:

```bash
go test ./internal/persistentstore/
```
