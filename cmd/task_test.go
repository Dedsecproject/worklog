package cmd

import (
	"testing"
	"time"
	"worklog/internal/config"
	"worklog/internal/model"
	"worklog/internal/storage"
)

func TestToggleAcceptsPrefixedSelectors(t *testing.T) {
	cfg = &config.Config{VaultPath: t.TempDir()}
	if err := storage.AppendTask(cfg.TasksFilePath(), &model.Task{
		Status:    model.StatusTodo,
		CreatedAt: time.Now(),
		Text:      "Fix auth",
	}); err != nil {
		t.Fatal(err)
	}

	captureStdout(t, func() error {
		return toggleCmd.RunE(toggleCmd, []string{"#t:1"})
	})
	tasks, err := storage.ScanTasks(cfg.TasksFilePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Status != model.StatusDoing {
		t.Fatalf("expected todo -> doing via #t:1, got %+v", tasks)
	}

	captureStdout(t, func() error {
		return toggleCmd.RunE(toggleCmd, []string{"t:1"})
	})
	tasks, err = storage.ScanTasks(cfg.TasksFilePath(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Status != model.StatusDone {
		t.Fatalf("expected doing -> done via t:1, got %+v", tasks)
	}
}
