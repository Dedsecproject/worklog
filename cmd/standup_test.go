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

func TestStandupIncludesArchivedCompletedTask(t *testing.T) {
	cfg = &config.Config{VaultPath: t.TempDir()}
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)

	archivePath := filepath.Join(cfg.ArchiveDirPath(), now.Format("2006-01")+".md")
	if err := os.MkdirAll(filepath.Dir(archivePath), 0755); err != nil {
		t.Fatal(err)
	}
	archived := &model.Task{
		Status:      model.StatusDone,
		CreatedAt:   yesterday,
		CompletedAt: &yesterday,
		Text:        "Archived completed task",
	}
	if err := storage.WriteArchiveFile(archivePath, now.Format("2006-01"), []*model.Task{archived}, nil); err != nil {
		t.Fatal(err)
	}
	if err := storage.AppendTask(cfg.TasksFilePath(), &model.Task{
		Status:    model.StatusDoing,
		CreatedAt: now,
		Text:      "Working task",
		Tags:      []string{"#dev"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := storage.AppendTask(cfg.TasksFilePath(), &model.Task{
		Status:    model.StatusTodo,
		CreatedAt: now,
		Text:      "Next task",
	}); err != nil {
		t.Fatal(err)
	}

	oldDays := standupDaysFlag
	oldCopy := standupCopyFlag
	standupDaysFlag = 0
	standupCopyFlag = false
	defer func() {
		standupDaysFlag = oldDays
		standupCopyFlag = oldCopy
	}()

	out := captureStdout(t, func() error {
		return standupCmd.RunE(standupCmd, nil)
	})
	for _, want := range []string{
		"### ✅ Completed Recently",
		"- Archived completed task",
		"### ⚡ Working on Today",
		"- Working task #dev",
		"### 📋 Up Next",
		"- Next task",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("standup output missing %q:\n%s", want, out)
		}
	}
}
