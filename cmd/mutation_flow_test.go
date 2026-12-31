package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"worklog/internal/config"
	"worklog/internal/model"
	"worklog/internal/storage"
)

func seedCommandVault(t *testing.T, tasks, journal string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("WORKLOG_DIR", dir)
	t.Setenv("WORKLOG_CONFIG", filepath.Join(dir, "config.json"))
	t.Setenv("EDITOR", "")
	t.Setenv("VISUAL", "")
	c, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	setTestValue(t, &cfg, c)
	if err := os.WriteFile(c.TasksFilePath(), []byte(tasks), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c.JournalFilePath(), []byte(journal), 0600); err != nil {
		t.Fatal(err)
	}
}

func setTestValue[T any](t *testing.T, target *T, value T) {
	t.Helper()
	old := *target
	t.Cleanup(func() { *target = old })
	*target = value
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func requireFileText(t *testing.T, path, want string) {
	t.Helper()
	if got := readTestFile(t, path); got != want {
		t.Fatalf("%s contains %q, want %q", path, got, want)
	}
}

func runHandler(t *testing.T, command *cobra.Command, args ...string) {
	t.Helper()
	if err := command.RunE(command, args); err != nil {
		t.Fatalf("%s %v: %v", command.CommandPath(), args, err)
	}
}

func TestRmRequiresQualifiedSelectorForCollidingLines(t *testing.T) {
	const tasks = "- [ ] Keep task\n"
	const journal = "- Remove note\n- Keep note\n"
	seedCommandVault(t, tasks, journal)
	setTestValue(t, &forceDelete, true)

	err := rmCmd.RunE(rmCmd, []string{"1"})
	if err == nil || !strings.Contains(err.Error(), "ambiguous selector") {
		t.Fatalf("rm 1 returned %v, want ambiguity error", err)
	}
	requireFileText(t, cfg.TasksFilePath(), tasks)
	requireFileText(t, cfg.JournalFilePath(), journal)

	runHandler(t, rmCmd, "j:1")
	requireFileText(t, cfg.TasksFilePath(), tasks)
	requireFileText(t, cfg.JournalFilePath(), "- Keep note\n")
	if _, err := storage.Undo(cfg.VaultPath); err != nil {
		t.Fatal(err)
	}
	requireFileText(t, cfg.JournalFilePath(), journal)
}

func TestEditTaskInlinePreservesCompletion(t *testing.T) {
	const prefix = "- [x] 2001-01-01 10:00 "
	const done = " (done: 2001-01-02 11:00)"
	const journal = "- Same line number\n"
	seedCommandVault(t, prefix+"Original"+done+" #old\n", journal)
	runHandler(t, editCmd, "t:1", "Updated", "description", "#new")
	requireFileText(t, cfg.TasksFilePath(), prefix+"Updated description"+done+" #new\n")
	requireFileText(t, cfg.JournalFilePath(), journal)
}

func TestTaskCreatesCompletedTaggedTask(t *testing.T) {
	seedCommandVault(t, "", "")
	runHandler(t, taskCmd, "done", "Ship", "release", "#ops")
	tasks, err := storage.ScanTasks(cfg.TasksFilePath(), nil)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("read tasks: count %d, err %v", len(tasks), err)
	}
	task := tasks[0]
	if task.Status != model.StatusDone || task.Text != "Ship release" || strings.Join(task.Tags, " ") != "#ops" ||
		task.CreatedAt.IsZero() || task.CompletedAt == nil || !task.CreatedAt.Equal(*task.CompletedAt) {
		t.Fatalf("unexpected saved task: %+v", task)
	}
}

func TestToggleUpdatesJournalTaskInPlace(t *testing.T) {
	const tasks = "- [ ] Keep task\n"
	seedCommandVault(t, tasks, "- [x] 2001-01-01 10:00 Review draft (done: 2001-01-02 12:00) #docs\n")
	runHandler(t, toggleCmd, "Review", "draft")
	requireFileText(t, cfg.JournalFilePath(), "- [ ] 2001-01-01 10:00 Review draft #docs\n")
	requireFileText(t, cfg.TasksFilePath(), tasks)
}
