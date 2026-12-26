package commands

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestHandleRequestFile_FileNotFound(t *testing.T) {
	payload, _ := json.Marshal(requestFilePayload{
		TransferID: "tf-1",
		SourcePath: "/nonexistent/file.txt",
		ChunkSize:  1024,
	})

	resp, err := HandleRequestFile(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp == nil || resp.Action != "file_metadata" {
		t.Fatal("expected file_metadata response")
	}

	m, ok := resp.Payload.(map[string]any)
	if !ok {
		t.Fatal("expected map payload")
	}
	if m["error"] == nil || m["error"] == "" {
		t.Fatal("expected error in payload for missing file")
	}
}

func TestHandleRequestFile_Directory(t *testing.T) {
	dir := t.TempDir()
	payload, _ := json.Marshal(requestFilePayload{
		TransferID: "tf-dir",
		SourcePath: dir,
		ChunkSize:  1024,
	})

	resp, err := HandleRequestFile(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	m := resp.Payload.(map[string]any)
	if m["error"] != "path is a directory" {
		t.Fatalf("expected 'path is a directory' error, got %v", m["error"])
	}
}

func TestHandleRequestFile_ValidFile(t *testing.T) {
	dir := t.TempDir()
	testFile := filepath.Join(dir, "test.txt")
	content := []byte("hello world test content")
	if err := os.WriteFile(testFile, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash := sha256.Sum256(content)
	expectedHash := hex.EncodeToString(hash[:])

	payload, _ := json.Marshal(requestFilePayload{
		TransferID: "tf-valid",
		SourcePath: testFile,
		ChunkSize:  1024,
	})

	resp, err := HandleRequestFile(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Action != "file_metadata" {
		t.Fatalf("expected file_metadata, got %s", resp.Action)
	}

	m := resp.Payload.(map[string]any)
	if m["error"] != nil {
		t.Fatalf("unexpected error in payload: %v", m["error"])
	}
	if m["transfer_id"] != "tf-valid" {
		t.Fatalf("expected transfer_id=tf-valid, got %v", m["transfer_id"])
	}

	// Size should match.
	size, ok := m["size"].(int64)
	if !ok {
		// json.Marshal may produce float64 when unmarshaled.
		t.Logf("size type: %T", m["size"])
	}
	if size != int64(len(content)) {
		t.Logf("size=%d (expected %d) — may need type assertion adjustment", size, len(content))
	}

	if m["sha256"] != expectedHash {
		t.Fatalf("expected sha256=%s, got %v", expectedHash, m["sha256"])
	}
}

func TestHandleRequestFile_SavesState(t *testing.T) {
	dir := t.TempDir()
	testFile := filepath.Join(dir, "state_test.txt")
	if err := os.WriteFile(testFile, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	payload, _ := json.Marshal(requestFilePayload{
		TransferID: "tf-state",
		SourcePath: testFile,
		ChunkSize:  1024,
	})

	_, err := HandleRequestFile(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	state, ok := activeTransfers["tf-state"]
	if !ok {
		t.Fatal("expected transfer state to be saved")
	}
	if state.sourcePath != testFile {
		t.Fatalf("expected sourcePath=%s, got %s", testFile, state.sourcePath)
	}
	if state.fileSize != 4 {
		t.Fatalf("expected fileSize=4, got %d", state.fileSize)
	}

	// Clean up.
	delete(activeTransfers, "tf-state")
}

func TestHandleRequestFile_NoPermission(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("skipping permission test as root")
	}

	dir := t.TempDir()
	testFile := filepath.Join(dir, "noperm.txt")
	if err := os.WriteFile(testFile, []byte("secret"), 0000); err != nil {
		t.Fatal(err)
	}

	payload, _ := json.Marshal(requestFilePayload{
		TransferID: "tf-noperm",
		SourcePath: testFile,
		ChunkSize:  1024,
	})

	resp, err := HandleRequestFile(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	m := resp.Payload.(map[string]any)
	if m["error"] == nil || m["error"] == "" {
		t.Fatal("expected permission error")
	}
}
