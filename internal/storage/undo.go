package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type UndoMeta struct {
	Action    string    `json:"action"`
	Timestamp time.Time `json:"timestamp"`
	Files     []string  `json:"files"`
	Created   []string  `json:"created,omitempty"`
}

// BackupDir returns the path to <vault>/.worklog/backups
func BackupDir(vaultDir string) string {
	return filepath.Join(vaultDir, ".worklog", "backups")
}

func vaultRelative(vaultDir, filePath string) string {
	rel, err := filepath.Rel(vaultDir, filePath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.Base(filePath)
	}
	return rel
}

// SaveBackup saves a snapshot of the given files before a mutation occurs.
// Paths that do not exist yet are recorded so Undo can remove files the mutation creates.
func SaveBackup(vaultDir string, action string, filePaths ...string) error {
	bDir := BackupDir(vaultDir)
	if err := os.MkdirAll(bDir, 0755); err != nil {
		return err
	}

	var backedUpFiles []string
	var createdFiles []string
	for _, fp := range filePaths {
		rel := vaultRelative(vaultDir, fp)
		if _, err := os.Stat(fp); os.IsNotExist(err) {
			createdFiles = append(createdFiles, rel)
			continue
		} else if err != nil {
			return fmt.Errorf("failed checking %s for backup: %w", rel, err)
		}
		dest := filepath.Join(bDir, rel+".bak")
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		if err := copyFile(fp, dest); err != nil {
			return fmt.Errorf("failed creating backup for %s: %w", rel, err)
		}
		backedUpFiles = append(backedUpFiles, rel)
	}

	meta := UndoMeta{
		Action:    action,
		Timestamp: time.Now(),
		Files:     backedUpFiles,
		Created:   createdFiles,
	}
	metaBytes, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}

	return WriteFileAtomic(filepath.Join(bDir, "meta.json"), metaBytes, 0644)
}

// Undo restores the files from the last backup and clears the backup state.
func Undo(vaultDir string) (*UndoMeta, error) {
	bDir := BackupDir(vaultDir)
	metaPath := filepath.Join(bDir, "meta.json")

	metaBytes, err := os.ReadFile(metaPath)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("no undo history available")
	} else if err != nil {
		return nil, fmt.Errorf("failed reading undo metadata: %w", err)
	}

	var meta UndoMeta
	if err := json.Unmarshal(metaBytes, &meta); err != nil {
		return nil, fmt.Errorf("corrupt undo metadata: %w", err)
	}

	// Restore each file
	for _, rel := range meta.Files {
		bakPath := filepath.Join(bDir, rel+".bak")
		targetPath := filepath.Join(vaultDir, rel)
		if _, err := os.Stat(bakPath); err != nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return nil, fmt.Errorf("failed creating directory for %s: %w", rel, err)
		}
		if err := copyFile(bakPath, targetPath); err != nil {
			return nil, fmt.Errorf("failed restoring %s: %w", rel, err)
		}
	}

	// Remove files that did not exist before the backed-up mutation
	for _, rel := range meta.Created {
		if err := os.Remove(filepath.Join(vaultDir, rel)); err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed removing created file %s: %w", rel, err)
		}
	}

	// Delete backup files only after every restore and cleanup succeeded
	for _, rel := range meta.Files {
		_ = os.Remove(filepath.Join(bDir, rel+".bak"))
	}
	_ = os.Remove(metaPath)
	return &meta, nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return WriteFileAtomic(dst, data, filePermOrDefault(src, 0644))
}
