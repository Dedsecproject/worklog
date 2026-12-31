package cmd

import (
	"os"
	"testing"
	"worklog/internal/config"
)

func TestRmAndInlineEditMultilineItems(t *testing.T) {
	cfg = &config.Config{VaultPath: t.TempDir()}

	tasksContent := "- [ ] 2026-11-06 14:30 Task one\n  task continuation\n- [ ] 2026-11-06 14:40 Task two\n"
	if err := os.WriteFile(cfg.TasksFilePath(), []byte(tasksContent), 0644); err != nil {
		t.Fatal(err)
	}
	journalContent := "- 2026-11-06 14:30 Entry one\n  entry continuation\n- 2026-11-06 14:40 Entry two\n"
	if err := os.WriteFile(cfg.JournalFilePath(), []byte(journalContent), 0644); err != nil {
		t.Fatal(err)
	}

	oldForce := forceDelete
	forceDelete = true
	defer func() { forceDelete = oldForce }()

	captureStdout(t, func() error {
		return rmCmd.RunE(rmCmd, []string{"t:1"})
	})
	data, err := os.ReadFile(cfg.TasksFilePath())
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "- [ ] 2026-11-06 14:40 Task two\n" {
		t.Errorf("multiline rm left orphan lines: %q", string(data))
	}

	captureStdout(t, func() error {
		return editCmd.RunE(editCmd, []string{"j:1", "Updated", "entry"})
	})
	data, err = os.ReadFile(cfg.JournalFilePath())
	if err != nil {
		t.Fatal(err)
	}
	want := "- 2026-11-06 14:30 Updated entry\n- 2026-11-06 14:40 Entry two\n"
	if string(data) != want {
		t.Errorf("multiline edit left orphan lines:\ngot:  %q\nwant: %q", string(data), want)
	}
}
