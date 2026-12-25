package system

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
)

const idFileName = ".gorat-id"

// GetOrCreateMachineID returns a stable client identifier that persists
// across process restarts on the same machine.
//
// Priority: 1) read from .gorat-id file  2) derive from OS machine-id
// and save  3) generate random and save.
func GetOrCreateMachineID() string {
	idPath := idFilePath()

	if data, err := os.ReadFile(idPath); err == nil {
		if id := strings.TrimSpace(string(data)); id != "" {
			return id
		}
	}

	id := deriveID()
	_ = os.MkdirAll(filepath.Dir(idPath), 0700)
	_ = os.WriteFile(idPath, []byte(id), 0600)
	return id
}

func deriveID() string {
	if seed := readOSMachineID(); seed != "" {
		hash := sha256.Sum256([]byte(seed))
		return "client-" + hex.EncodeToString(hash[:8])
	}
	return "client-" + randomHex(8)
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func idFilePath() string {
	exe, err := os.Executable()
	if err != nil {
		return idFileName
	}
	return filepath.Join(filepath.Dir(exe), idFileName)
}

// readMachineIDFile is a helper used by the OS-specific files.
func readMachineIDFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}
