package fileutilities

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSetBaseDir(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	err := SetBaseDir(tempDir)
	if err != nil {
		t.Fatalf("SetBaseDir failed: %v", err)
	}

	absPath, _ := filepath.Abs(tempDir)
	if BaseDir != absPath {
		t.Errorf("expected BaseDir to be %s, got %s", absPath, BaseDir)
	}
}

func TestSetBaseDirRelative(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	err := SetBaseDir(".")
	if err != nil {
		t.Fatalf("SetBaseDir with relative path failed: %v", err)
	}

	cwd, _ := os.Getwd()
	if BaseDir != cwd {
		t.Errorf("expected BaseDir to be %s, got %s", cwd, BaseDir)
	}
}

func TestRelativePath(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	BaseDir = "/home/user/project"

	tests := []struct {
		absPath  string
		wantRel  string
		wantErr  bool
	}{
		{"/home/user/project/subdir/file.txt", "subdir/file.txt", false},
		{"/home/user/project/file.txt", "file.txt", false},
		{"/home/user/project", ".", false},
		{"/home/user/other/file.txt", "../other/file.txt", false},
	}

	for _, tt := range tests {
		t.Run(tt.absPath, func(t *testing.T) {
			rel, err := RelativePath(tt.absPath)
			if (err != nil) != tt.wantErr {
				t.Errorf("RelativePath(%q) error = %v, wantErr %v", tt.absPath, err, tt.wantErr)
				return
			}
			if rel != tt.wantRel {
				t.Errorf("RelativePath(%q) = %q, want %q", tt.absPath, rel, tt.wantRel)
			}
		})
	}
}

func TestResolvePath(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	BaseDir = "/test/base"
	result := resolvePath("subdir/file.txt")
	expected := "/test/base/subdir/file.txt"

	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestCreateFile(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := CreateFile("test.txt")
	if err != nil {
		t.Fatalf("CreateFile failed: %v", err)
	}

	fullPath := filepath.Join(tempDir, "test.txt")
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		t.Error("file was not created")
	}
}

func TestCreateFileWithNestedDir(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := CreateFile("nested/dir/test.txt")
	if err != nil {
		t.Fatalf("CreateFile with nested dir failed: %v", err)
	}

	fullPath := filepath.Join(tempDir, "nested/dir/test.txt")
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		t.Error("nested file was not created")
	}
}

func TestWriteAndReadFile(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	testData := []byte("hello, world!")
	err := WriteFile("test.txt", testData)
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	readData, err := ReadFile("test.txt")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	if string(readData) != string(testData) {
		t.Errorf("expected %s, got %s", string(testData), string(readData))
	}
}

func TestReadNonExistentFile(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	_, err := ReadFile("nonexistent.txt")
	if err == nil {
		t.Error("expected error reading non-existent file")
	}
}

func TestDeleteFile(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := CreateFile("todelete.txt")
	if err != nil {
		t.Fatalf("CreateFile failed: %v", err)
	}

	err = DeleteFile("todelete.txt")
	if err != nil {
		t.Fatalf("DeleteFile failed: %v", err)
	}

	fullPath := filepath.Join(tempDir, "todelete.txt")
	if _, err := os.Stat(fullPath); !os.IsNotExist(err) {
		t.Error("file was not deleted")
	}
}

func TestDeleteNonExistentFile(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := DeleteFile("nonexistent.txt")
	if err == nil {
		t.Error("expected error deleting non-existent file")
	}
}

func TestDeleteDirectory(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := CreateFile("toremove/nested/file.txt")
	if err != nil {
		t.Fatalf("CreateFile failed: %v", err)
	}

	err = DeleteDirectory("toremove")
	if err != nil {
		t.Fatalf("DeleteDirectory failed: %v", err)
	}

	dirPath := filepath.Join(tempDir, "toremove")
	if _, err := os.Stat(dirPath); !os.IsNotExist(err) {
		t.Error("directory was not deleted")
	}
}

func TestCreateDirectory(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := CreateDirectory("newdir/subdir/deepdir")
	if err != nil {
		t.Fatalf("CreateDirectory failed: %v", err)
	}

	dirPath := filepath.Join(tempDir, "newdir/subdir")
	info, err := os.Stat(dirPath)
	if os.IsNotExist(err) {
		t.Error("directory was not created")
	}
	if err == nil && !info.IsDir() {
		t.Error("expected a directory")
	}
}

func TestCreateDirectoryAlreadyExists(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := CreateDirectory("existingdir/sub")
	if err != nil {
		t.Fatalf("CreateDirectory failed: %v", err)
	}

	err = CreateDirectory("existingdir/sub")
	if err != nil {
		t.Fatalf("CreateDirectory should not fail if directory exists: %v", err)
	}
}

func TestFileDirExists(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	if FileDirExists("nonexistent.txt") {
		t.Error("FileDirExists returned true for non-existent file")
	}

	err := CreateFile("exists.txt")
	if err != nil {
		t.Fatalf("CreateFile failed: %v", err)
	}

	if !FileDirExists("exists.txt") {
		t.Error("FileDirExists returned false for existing file")
	}

	err = CreateDirectory("existsdir/subdir")
	if err != nil {
		t.Fatalf("CreateDirectory failed: %v", err)
	}

	if !FileDirExists("existsdir") {
		t.Error("FileDirExists returned false for existing directory")
	}
}

func TestGetFileInfo(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	beforeCreate := time.Now().Add(-time.Second)
	err := WriteFile("infotest.txt", []byte("test content"))
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	afterCreate := time.Now().Add(time.Second)

	info, err := GetFileInfo("infotest.txt")
	if err != nil {
		t.Fatalf("GetFileInfo failed: %v", err)
	}

	if info.CreatedAt.Before(beforeCreate) || info.CreatedAt.After(afterCreate) {
		t.Errorf("CreatedAt %v not in expected range [%v, %v]", info.CreatedAt, beforeCreate, afterCreate)
	}

	if info.ModifiedAt.Before(beforeCreate) || info.ModifiedAt.After(afterCreate) {
		t.Errorf("ModifiedAt %v not in expected range [%v, %v]", info.ModifiedAt, beforeCreate, afterCreate)
	}
}

func TestGetFileInfoNonExistent(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	_, err := GetFileInfo("nonexistent.txt")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestAppendFile(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := WriteFile("append.txt", []byte("hello"))
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	err = AppendFile("append.txt", []byte(" world"))
	if err != nil {
		t.Fatalf("AppendFile failed: %v", err)
	}

	data, err := ReadFile("append.txt")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	expected := "hello world"
	if string(data) != expected {
		t.Errorf("expected %s, got %s", expected, string(data))
	}
}

func TestScanDirectory(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := WriteFile("scantest/file1.txt", []byte("content1"))
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	err = WriteFile("scantest/file2.txt", []byte("content2"))
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	err = WriteFile("scantest/subdir/file3.txt", []byte("content3"))
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	entries, err := ScanDirectory("scantest")
	if err != nil {
		t.Fatalf("ScanDirectory failed: %v", err)
	}

	if len(entries) != 4 {
		t.Errorf("expected 4 entries, got %d", len(entries))
	}

	entryMap := make(map[string]bool)
	for _, e := range entries {
		entryMap[e.Path] = e.IsDir
	}

	if isDir, ok := entryMap["file1.txt"]; !ok || isDir {
		t.Error("file1.txt should exist and be a file")
	}
	if isDir, ok := entryMap["file2.txt"]; !ok || isDir {
		t.Error("file2.txt should exist and be a file")
	}
	if isDir, ok := entryMap["subdir"]; !ok || !isDir {
		t.Error("subdir should exist and be a directory")
	}
	if isDir, ok := entryMap["subdir/file3.txt"]; !ok || isDir {
		t.Error("subdir/file3.txt should exist and be a file")
	}
}

func TestScanDirectoryEmpty(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := os.MkdirAll(filepath.Join(tempDir, "emptydir"), 0755)
	if err != nil {
		t.Fatalf("failed to create empty dir: %v", err)
	}

	entries, err := ScanDirectory("emptydir")
	if err != nil {
		t.Fatalf("ScanDirectory failed: %v", err)
	}

	if len(entries) != 0 {
		t.Errorf("expected 0 entries for empty dir, got %d", len(entries))
	}
}

func TestScanDirectoryNonExistent(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	_, err := ScanDirectory("nonexistent")
	if err == nil {
		t.Error("expected error scanning non-existent directory")
	}
}

func TestSplitFilename(t *testing.T) {
	tests := []struct {
		input    string
		wantName string
		wantExt  string
	}{
		{"file.txt", "file", "txt"},
		{"file.name.txt", "file.name", "txt"},
		{"file.multiple.dots.tar.gz", "file.multiple.dots.tar", "gz"},
		{"noextension", "noextension", ""},
		{".gitignore", ".gitignore", ""},
		{".hidden.txt", ".hidden", "txt"},
		{"file.", "file.", ""},
		{"path/to/file.txt", "file", "txt"},
		{"path/to/file.name.txt", "file.name", "txt"},
		{"", ".", ""},
		{".", ".", ""},
		{"..", "..", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := SplitFilename(tt.input)
			if result.Name != tt.wantName {
				t.Errorf("SplitFilename(%q).Name = %q, want %q", tt.input, result.Name, tt.wantName)
			}
			if result.Extension != tt.wantExt {
				t.Errorf("SplitFilename(%q).Extension = %q, want %q", tt.input, result.Extension, tt.wantExt)
			}
		})
	}
}

func TestCopyFile(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := WriteFile("source.txt", []byte("content to copy"))
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	err = CopyFile("source.txt", "destination.txt")
	if err != nil {
		t.Fatalf("CopyFile failed: %v", err)
	}

	data, err := ReadFile("destination.txt")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	if string(data) != "content to copy" {
		t.Errorf("expected 'content to copy', got %s", string(data))
	}
}

func TestCopyFileToNestedDir(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := WriteFile("source.txt", []byte("nested copy"))
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	err = CopyFile("source.txt", "nested/dir/destination.txt")
	if err != nil {
		t.Fatalf("CopyFile failed: %v", err)
	}

	if !FileDirExists("nested/dir/destination.txt") {
		t.Error("destination file should exist")
	}
}

func TestCopyFileNonExistent(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := CopyFile("nonexistent.txt", "dest.txt")
	if err == nil {
		t.Error("expected error copying non-existent file")
	}
}

func TestAppendFileCreatesIfNotExists(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir := t.TempDir()
	BaseDir = tempDir

	err := AppendFile("newappend.txt", []byte("new content"))
	if err != nil {
		t.Fatalf("AppendFile failed: %v", err)
	}

	data, err := ReadFile("newappend.txt")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	if string(data) != "new content" {
		t.Errorf("expected 'new content', got %s", string(data))
	}
}
