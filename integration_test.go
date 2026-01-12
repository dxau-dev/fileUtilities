//go:build integration

package fileutilities

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIntegration_FullFileLifecycle(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir, err := os.MkdirTemp("", "fileutilities_integration_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	err = SetBaseDir(tempDir)
	if err != nil {
		t.Fatalf("SetBaseDir failed: %v", err)
	}

	t.Run("create empty file", func(t *testing.T) {
		err := CreateFile("lifecycle/test.txt")
		if err != nil {
			t.Fatalf("CreateFile failed: %v", err)
		}

		if !FileDirExists("lifecycle/test.txt") {
			t.Error("file should exist after creation")
		}
	})

	t.Run("write content to file", func(t *testing.T) {
		content := []byte("initial content")
		err := WriteFile("lifecycle/test.txt", content)
		if err != nil {
			t.Fatalf("WriteFile failed: %v", err)
		}

		data, err := ReadFile("lifecycle/test.txt")
		if err != nil {
			t.Fatalf("ReadFile failed: %v", err)
		}

		if string(data) != "initial content" {
			t.Errorf("expected 'initial content', got '%s'", string(data))
		}
	})

	t.Run("append to file", func(t *testing.T) {
		err := AppendFile("lifecycle/test.txt", []byte(" - appended"))
		if err != nil {
			t.Fatalf("AppendFile failed: %v", err)
		}

		data, err := ReadFile("lifecycle/test.txt")
		if err != nil {
			t.Fatalf("ReadFile failed: %v", err)
		}

		expected := "initial content - appended"
		if string(data) != expected {
			t.Errorf("expected '%s', got '%s'", expected, string(data))
		}
	})

	t.Run("get file info", func(t *testing.T) {
		info, err := GetFileInfo("lifecycle/test.txt")
		if err != nil {
			t.Fatalf("GetFileInfo failed: %v", err)
		}

		if info.CreatedAt.IsZero() {
			t.Error("CreatedAt should not be zero")
		}

		if info.ModifiedAt.IsZero() {
			t.Error("ModifiedAt should not be zero")
		}

		if info.ModifiedAt.Before(info.CreatedAt) {
			t.Error("ModifiedAt should not be before CreatedAt")
		}
	})

	t.Run("delete file", func(t *testing.T) {
		err := DeleteFile("lifecycle/test.txt")
		if err != nil {
			t.Fatalf("DeleteFile failed: %v", err)
		}

		if FileDirExists("lifecycle/test.txt") {
			t.Error("file should not exist after deletion")
		}
	})

	t.Run("delete directory", func(t *testing.T) {
		err := DeleteDirectory("lifecycle")
		if err != nil {
			t.Fatalf("DeleteDirectory failed: %v", err)
		}

		dirPath := filepath.Join(tempDir, "lifecycle")
		if _, err := os.Stat(dirPath); !os.IsNotExist(err) {
			t.Error("directory should not exist after deletion")
		}
	})
}

func TestIntegration_ModifiedTimeUpdatesOnWrite(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir, err := os.MkdirTemp("", "fileutilities_modtime_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	err = SetBaseDir(tempDir)
	if err != nil {
		t.Fatalf("SetBaseDir failed: %v", err)
	}

	err = WriteFile("modtime.txt", []byte("first write"))
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	info1, err := GetFileInfo("modtime.txt")
	if err != nil {
		t.Fatalf("GetFileInfo failed: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	err = WriteFile("modtime.txt", []byte("second write"))
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	info2, err := GetFileInfo("modtime.txt")
	if err != nil {
		t.Fatalf("GetFileInfo failed: %v", err)
	}

	if !info2.ModifiedAt.After(info1.ModifiedAt) {
		t.Errorf("ModifiedAt should be updated after write: first=%v, second=%v",
			info1.ModifiedAt, info2.ModifiedAt)
	}
}

func TestIntegration_MultipleNestedDirectories(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir, err := os.MkdirTemp("", "fileutilities_nested_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	err = SetBaseDir(tempDir)
	if err != nil {
		t.Fatalf("SetBaseDir failed: %v", err)
	}

	files := []string{
		"level1/file.txt",
		"level1/level2/file.txt",
		"level1/level2/level3/file.txt",
		"other/path/deeply/nested/file.txt",
	}

	for _, f := range files {
		err := WriteFile(f, []byte("content for "+f))
		if err != nil {
			t.Fatalf("WriteFile failed for %s: %v", f, err)
		}
	}

	for _, f := range files {
		if !FileDirExists(f) {
			t.Errorf("file %s should exist", f)
		}

		data, err := ReadFile(f)
		if err != nil {
			t.Errorf("ReadFile failed for %s: %v", f, err)
			continue
		}

		expected := "content for " + f
		if string(data) != expected {
			t.Errorf("expected '%s', got '%s'", expected, string(data))
		}
	}

	err = DeleteDirectory("level1")
	if err != nil {
		t.Fatalf("DeleteDirectory failed: %v", err)
	}

	for _, f := range files[:3] {
		if FileDirExists(f) {
			t.Errorf("file %s should not exist after parent deletion", f)
		}
	}

	if !FileDirExists(files[3]) {
		t.Error("other/path file should still exist")
	}
}

func TestIntegration_LargeFileOperations(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir, err := os.MkdirTemp("", "fileutilities_large_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	err = SetBaseDir(tempDir)
	if err != nil {
		t.Fatalf("SetBaseDir failed: %v", err)
	}

	largeData := make([]byte, 10*1024*1024) // 10MB
	for i := range largeData {
		largeData[i] = byte(i % 256)
	}

	err = WriteFile("large.bin", largeData)
	if err != nil {
		t.Fatalf("WriteFile failed for large file: %v", err)
	}

	readData, err := ReadFile("large.bin")
	if err != nil {
		t.Fatalf("ReadFile failed for large file: %v", err)
	}

	if len(readData) != len(largeData) {
		t.Errorf("expected %d bytes, got %d bytes", len(largeData), len(readData))
	}

	for i := 0; i < len(largeData); i++ {
		if readData[i] != largeData[i] {
			t.Errorf("data mismatch at byte %d: expected %d, got %d", i, largeData[i], readData[i])
			break
		}
	}
}

func TestIntegration_ConcurrentOperations(t *testing.T) {
	originalBaseDir := BaseDir
	defer func() { BaseDir = originalBaseDir }()

	tempDir, err := os.MkdirTemp("", "fileutilities_concurrent_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	err = SetBaseDir(tempDir)
	if err != nil {
		t.Fatalf("SetBaseDir failed: %v", err)
	}

	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() { done <- true }()

			filename := filepath.Join("concurrent", string(rune('a'+id))+".txt")
			content := []byte("content from goroutine")

			if err := WriteFile(filename, content); err != nil {
				t.Errorf("goroutine %d: WriteFile failed: %v", id, err)
				return
			}

			data, err := ReadFile(filename)
			if err != nil {
				t.Errorf("goroutine %d: ReadFile failed: %v", id, err)
				return
			}

			if string(data) != string(content) {
				t.Errorf("goroutine %d: content mismatch", id)
			}
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}
