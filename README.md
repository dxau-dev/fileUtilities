# fileutilities

A Go package for file manipulation with all operations relative to a configurable base directory.

## Installation

```go
import "github.com/dxau-dev/fileUtilities"
```

## Usage

All file operations are relative to `BaseDir`, which defaults to the current working directory when the package is initialized. Use `SetBaseDir` to change the base directory.

```go
package main

import (
    "fmt"
    "github.com/dxau-dev/fileUtilities"
)

func main() {
    // Optionally set a custom base directory
    err := fileutilities.SetBaseDir("/path/to/project")
    if err != nil {
        panic(err)
    }

    // Write a file
    err = fileutilities.WriteFile("data/config.json", []byte(`{"key": "value"}`))
    if err != nil {
        panic(err)
    }

    // Read the file back
    data, err := fileutilities.ReadFile("data/config.json")
    if err != nil {
        panic(err)
    }
    fmt.Println(string(data))
}
```

## API Reference

### Variables

| Variable | Type | Description |
|----------|------|-------------|
| `BaseDir` | `string` | Base directory for all file operations. Defaults to current working directory. |

### Types

#### FileInfo

```go
type FileInfo struct {
    CreatedAt  time.Time
    ModifiedAt time.Time
}
```

#### DirEntry

```go
type DirEntry struct {
    Path  string
    IsDir bool
}
```

#### FilenameParts

```go
type FilenameParts struct {
    Name      string
    Extension string
}
```

### Functions

#### Configuration

| Function | Signature | Description |
|----------|-----------|-------------|
| `SetBaseDir` | `(dir string) error` | Sets the base directory for all operations. Resolves relative paths to absolute. |

#### File Operations

| Function | Signature | Description |
|----------|-----------|-------------|
| `CreateFile` | `(relativePath string) error` | Creates an empty file, including parent directories |
| `ReadFile` | `(relativePath string) ([]byte, error)` | Reads and returns file contents |
| `WriteFile` | `(relativePath string, data []byte) error` | Writes data to a file, creating parent directories |
| `AppendFile` | `(relativePath string, data []byte) error` | Appends data to a file, creates if not exists |
| `DeleteFile` | `(relativePath string) error` | Deletes a file |
| `CopyFile` | `(src, dst string) error` | Copies a file from source to destination |

#### Directory Operations

| Function | Signature | Description |
|----------|-----------|-------------|
| `CreateDirectory` | `(relativePath string) error` | Creates a directory including parents |
| `DeleteDirectory` | `(relativePath string) error` | Recursively deletes a directory |
| `ScanDirectory` | `(relativePath string) ([]DirEntry, error)` | Recursively lists all files and directories |

#### Path Utilities

| Function | Signature | Description |
|----------|-----------|-------------|
| `RelativePath` | `(absolutePath string) (string, error)` | Returns path relative to BaseDir |
| `FileDirExists` | `(relativePath string) bool` | Checks if a file or directory exists |
| `SplitFilename` | `(filename string) FilenameParts` | Splits filename into name and extension |
| `GetFileInfo` | `(relativePath string) (*FileInfo, error)` | Returns file creation and modification times |

## Examples

### Setting a Custom Base Directory

```go
// Set to an absolute path
err := fileutilities.SetBaseDir("/var/data/myapp")

// Or use a relative path (will be resolved to absolute)
err := fileutilities.SetBaseDir("./data")
```

### Scanning a Directory

```go
entries, err := fileutilities.ScanDirectory("mydir")
if err != nil {
    panic(err)
}

for _, entry := range entries {
    if entry.IsDir {
        fmt.Printf("[DIR]  %s\n", entry.Path)
    } else {
        fmt.Printf("[FILE] %s\n", entry.Path)
    }
}
```

### Splitting a Filename

```go
parts := fileutilities.SplitFilename("document.name.pdf")
fmt.Println(parts.Name)      // "document.name"
fmt.Println(parts.Extension) // "pdf"

// Handles edge cases
parts = fileutilities.SplitFilename(".gitignore")
fmt.Println(parts.Name)      // ".gitignore"
fmt.Println(parts.Extension) // ""
```

### Getting File Timestamps

```go
info, err := fileutilities.GetFileInfo("myfile.txt")
if err != nil {
    panic(err)
}
fmt.Printf("Created: %v\n", info.CreatedAt)
fmt.Printf("Modified: %v\n", info.ModifiedAt)
```

### Copying Files

```go
// Copy to same directory
err := fileutilities.CopyFile("original.txt", "backup.txt")

// Copy to nested directory (creates directories automatically)
err = fileutilities.CopyFile("config.json", "backups/2024/config.json")
```

## Testing

Run unit tests:

```bash
go test -v ./...
```

Run integration tests:

```bash
go test -v -tags=integration ./...
```

## Platform Notes

- `GetFileInfo` uses `syscall.Stat_t` for file birth time, which is macOS-specific. On Linux, birth time may not be available.
