package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"worklog/internal/config"
	"worklog/internal/model"
	"worklog/internal/storage"
)

func TestMaybeAutoArchiveBacksUpAndArchives(t *testing.T) {
	tmpDir := t.TempDir()
	vaultPath := filepath.Join(tmpDir, "vault")
	configPath := filepath.Join(tmpDir, "config.json")
	t.Setenv("WORKLOG_CONFIG", configPath)
	cfg = &config.Config{
		VaultPath:      vaultPath,
		PersistedVault: vaultPath,
		ConfigPath:     configPath,
	}
	if err := cfg.EnsureDir(); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	prev := time.Date(now.Year(), now.Month(), 1, 10, 0, 0, 0, time.Local).AddDate(0, -1, 0)
	prevMonth := prev.Format("2006-01")
	if err := storage.AppendEntry(cfg.JournalFilePath(), &model.Entry{Timestamp: prev, Text: "Past month note"}); err != nil {
		t.Fatal(err)
	}
	if err := storage.AppendTask(cfg.TasksFilePath(), &model.Task{Status: model.StatusDone, CreatedAt: prev, CompletedAt: &prev, Text: "Past month done"}); err != nil {
		t.Fatal(err)
	}
	if err := storage.AppendTask(cfg.TasksFilePath(), &model.Task{Status: model.StatusTodo, CreatedAt: prev, Text: "Backlog stays"}); err != nil {
		t.Fatal(err)
	}
	if err := storage.AppendEntry(cfg.JournalFilePath(), &model.Entry{Timestamp: now, Text: "Current note"}); err != nil {
		t.Fatal(err)
	}

	maybeAutoArchive(nil)

	archiveFile := filepath.Join(cfg.ArchiveDirPath(), prevMonth+".md")
	data, err := os.ReadFile(archiveFile)
	if err != nil {
		t.Fatalf("archive file missing: %v", err)
	}
	if !strings.Contains(string(data), "Past month note") || !strings.Contains(string(data), "Past month done") {
		t.Errorf("archive content incomplete: %s", string(data))
	}
	if cfg.LastArchiveCheck != now.Format("2006-01") {
		t.Errorf("LastArchiveCheck = %q, want current month", cfg.LastArchiveCheck)
	}
	metaPath := filepath.Join(storage.BackupDir(vaultPath), "meta.json")
	metaData, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatalf("auto-archive did not save backup: %v", err)
	}
	if !strings.Contains(string(metaData), "auto-archive") {
		t.Errorf("unexpected backup metadata: %s", string(metaData))
	}

	if _, err := storage.Undo(vaultPath); err != nil {
		t.Fatalf("undo after auto-archive failed: %v", err)
	}
	if _, err := os.Stat(archiveFile); !os.IsNotExist(err) {
		t.Errorf("undo should remove archive file created by auto-archive")
	}
	entries, err := storage.ScanEntries(cfg.JournalFilePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Errorf("undo should restore both journal entries, got %d", len(entries))
	}
}
