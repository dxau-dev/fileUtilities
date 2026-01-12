package fileutilities

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var BaseDir string

func init() {
	dir, err := os.Getwd()
	if err != nil {
		panic(fmt.Sprintf("failed to get working directory: %v", err))
	}
	BaseDir = dir
}

func SetBaseDir(dir string) error {
	absPath, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("failed to resolve absolute path: %w", err)
	}
	BaseDir = absPath
	return nil
}

func resolvePath(relativePath string) string {
	return filepath.Join(BaseDir, relativePath)
}

func RelativePath(absolutePath string) (string, error) {
	relPath, err := filepath.Rel(BaseDir, absolutePath)
	if err != nil {
		return "", fmt.Errorf("failed to get relative path: %w", err)
	}
	return relPath, nil
}

func CreateFile(relativePath string) error {
	fullPath := resolvePath(relativePath)

	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	file, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	return nil
}

func ReadFile(relativePath string) ([]byte, error) {
	fullPath := resolvePath(relativePath)

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return data, nil
}

func WriteFile(relativePath string, data []byte) error {
	fullPath := resolvePath(relativePath)

	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func DeleteFile(relativePath string) error {
	fullPath := resolvePath(relativePath)

	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

func CreateDirectory(relativePath string) error {
	fullPath := resolvePath(relativePath)

	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return nil
}

func DeleteDirectory(relativePath string) error {
	fullPath := resolvePath(relativePath)

	if err := os.RemoveAll(fullPath); err != nil {
		return fmt.Errorf("failed to delete directory: %w", err)
	}

	return nil
}

func FileDirExists(relativePath string) bool {
	fullPath := resolvePath(relativePath)
	_, err := os.Stat(fullPath)
	return err == nil
}

type FileInfo struct {
	CreatedAt  time.Time
	ModifiedAt time.Time
}

func GetFileInfo(relativePath string) (*FileInfo, error) {
	fullPath := resolvePath(relativePath)

	info, err := os.Stat(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	stat := info.Sys().(*syscall.Stat_t)

	return &FileInfo{
		CreatedAt:  time.Unix(stat.Birthtimespec.Sec, stat.Birthtimespec.Nsec),
		ModifiedAt: info.ModTime(),
	}, nil
}

type DirEntry struct {
	Path  string
	IsDir bool
}

func ScanDirectory(relativePath string) ([]DirEntry, error) {
	fullPath := resolvePath(relativePath)
	var entries []DirEntry

	err := filepath.WalkDir(fullPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(fullPath, path)
		if err != nil {
			return err
		}

		if relPath == "." {
			return nil
		}

		entries = append(entries, DirEntry{
			Path:  relPath,
			IsDir: d.IsDir(),
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to scan directory: %w", err)
	}

	return entries, nil
}

type FilenameParts struct {
	Name      string
	Extension string
}

func SplitFilename(filename string) FilenameParts {
	base := filepath.Base(filename)

	if base == "" || base == "." || base == ".." {
		return FilenameParts{Name: base, Extension: ""}
	}

	if strings.HasPrefix(base, ".") && !strings.Contains(base[1:], ".") {
		return FilenameParts{Name: base, Extension: ""}
	}

	if strings.HasSuffix(base, ".") {
		return FilenameParts{Name: base, Extension: ""}
	}

	lastDot := strings.LastIndex(base, ".")
	if lastDot == -1 {
		return FilenameParts{Name: base, Extension: ""}
	}

	return FilenameParts{
		Name:      base[:lastDot],
		Extension: base[lastDot+1:],
	}
}

func CopyFile(srcRelativePath, dstRelativePath string) error {
	srcPath := resolvePath(srcRelativePath)
	dstPath := resolvePath(dstRelativePath)

	data, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to read source file: %w", err)
	}

	dir := filepath.Dir(dstPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	if err := os.WriteFile(dstPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write destination file: %w", err)
	}

	return nil
}

func AppendFile(relativePath string, data []byte) error {
	fullPath := resolvePath(relativePath)

	file, err := os.OpenFile(fullPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file for append: %w", err)
	}
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return fmt.Errorf("failed to append to file: %w", err)
	}

	return nil
}
