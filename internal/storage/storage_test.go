package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"worklog/internal/model"
)

func TestAppendAndScan(t *testing.T) {
	tempDir := t.TempDir()
	tasksFile := filepath.Join(tempDir, "tasks.md")
	journalFile := filepath.Join(tempDir, "journal.md")

	now := time.Date(2026, 11, 6, 14, 30, 0, 0, time.Local)

	task1 := &model.Task{
		Status:    model.StatusTodo,
		CreatedAt: now,
		Text:      "Task one",
		Tags:      []string{"#devops"},
	}
	task2 := &model.Task{
		Status:    model.StatusDoing,
		CreatedAt: now.Add(time.Minute),
		Text:      "Task two",
		Tags:      []string{"#frontend"},
	}

	if err := AppendTask(tasksFile, task1); err != nil {
		t.Fatalf("AppendTask failed: %v", err)
	}
	if err := AppendTask(tasksFile, task2); err != nil {
		t.Fatalf("AppendTask failed: %v", err)
	}

	tasks, err := ScanTasks(tasksFile, nil)
	if err != nil {
		t.Fatalf("ScanTasks failed: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].Text != "Task one" || tasks[0].Status != model.StatusTodo {
		t.Errorf("task 0 mismatch: %+v", tasks[0])
	}
	if tasks[1].Text != "Task two" || tasks[1].Status != model.StatusDoing {
		t.Errorf("task 1 mismatch: %+v", tasks[1])
	}

	entry1 := &model.Entry{
		Timestamp: now,
		Text:      "Journal entry one",
		Tags:      []string{"#devops"},
	}
	if err := AppendEntry(journalFile, entry1); err != nil {
		t.Fatalf("AppendEntry failed: %v", err)
	}

	entries, err := ScanEntries(journalFile, nil)
	if err != nil {
		t.Fatalf("ScanEntries failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	tags, counts, err := CollectTags(tasksFile, journalFile)
	if err != nil {
		t.Fatalf("CollectTags failed: %v", err)
	}
	if len(tags) != 2 {
		t.Fatalf("expected 2 unique tags, got %d", len(tags))
	}
	if counts["#devops"] != 2 {
		t.Errorf("expected count for #devops to be 2, got %d", counts["#devops"])
	}
}

func TestAtomicMutations(t *testing.T) {
	tempDir := t.TempDir()
	tasksFile := filepath.Join(tempDir, "tasks.md")

	now := time.Date(2026, 11, 6, 14, 30, 0, 0, time.Local)
	task1 := &model.Task{Status: model.StatusTodo, CreatedAt: now, Text: "Task to toggle"}
	task2 := &model.Task{Status: model.StatusTodo, CreatedAt: now, Text: "Task to delete"}

	_ = AppendTask(tasksFile, task1)
	_ = AppendTask(tasksFile, task2)

	// Test FindTaskBySelector
	found, err := FindTaskBySelector(tasksFile, "toggle")
	if err != nil {
		t.Fatalf("FindTaskBySelector failed: %v", err)
	}
	if found.Text != "Task to toggle" {
		t.Errorf("unexpected task: %v", found)
	}

	// Toggle task 1 (at line 1)
	updated, err := ToggleTask(tasksFile, 1, now.Add(time.Hour))
	if err != nil {
		t.Fatalf("ToggleTask failed: %v", err)
	}
	if updated.Status != model.StatusDoing {
		t.Errorf("expected StatusDoing, got %s", updated.Status)
	}

	// Delete task 2 (at line 2)
	removed, err := DeleteLines(tasksFile, 2, 1)
	if err != nil {
		t.Fatalf("DeleteLines failed: %v", err)
	}
	if !strings.Contains(removed, "Task to delete") {
		t.Errorf("unexpected removed line: %s", removed)
	}

	// Verify only 1 task remains
	tasks, err := ScanTasks(tasksFile, nil)
	if err != nil {
		t.Fatalf("ScanTasks failed: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task remaining, got %d", len(tasks))
	}

	// Verify file permissions are preserved (0644, not downgraded to 0600 by tempfile)
	info, err := os.Stat(tasksFile)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if info.Mode().Perm() != 0644 {
		t.Errorf("expected file mode 0644, got %o", info.Mode().Perm())
	}
}

func TestTailLines(t *testing.T) {
	tempDir := t.TempDir()
	file := filepath.Join(tempDir, "test.txt")

	content := "line 1\nline 2\nline 3\nline 4\nline 5\n"
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	tail, err := TailLines(file, 3)
	if err != nil {
		t.Fatalf("TailLines failed: %v", err)
	}
	if len(tail) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(tail))
	}
	if tail[0] != "line 3" || tail[2] != "line 5" {
		t.Errorf("unexpected tail contents: %v", tail)
	}
}

func TestMultilineTaskScanning(t *testing.T) {
	tempDir := t.TempDir()
	tasksFile := filepath.Join(tempDir, "tasks.md")

	content := "- [ ] 2026-11-06 14:30 Main task description\n  Continuation line one\n  Continuation line two\n- [/] 2026-11-06 14:40 Second task\n"
	if err := os.WriteFile(tasksFile, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	tasks, err := ScanTasks(tasksFile, nil)
	if err != nil {
		t.Fatalf("ScanTasks failed: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}

	if !strings.Contains(tasks[0].Text, "Continuation line one") {
		t.Errorf("expected continuation in task 0, got %q", tasks[0].Text)
	}
	if !strings.Contains(tasks[0].Text, "Continuation line two") {
		t.Errorf("expected continuation 2 in task 0, got %q", tasks[0].Text)
	}
}

func TestMultilineTaskFilteredScanning(t *testing.T) {
	tempDir := t.TempDir()
	tasksFile := filepath.Join(tempDir, "tasks.md")

	content := "- [ ] 2026-11-06 14:30 Task One Keep\n- [ ] 2026-11-06 14:40 Task Two Filter Out\n  Continuation for task two\n- [ ] 2026-11-06 14:50 Task Three Keep\n"
	if err := os.WriteFile(tasksFile, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	// Filter out Task Two
	tasks, err := ScanTasks(tasksFile, func(tk *model.Task) bool {
		return strings.Contains(tk.Text, "Keep")
	})
	if err != nil {
		t.Fatalf("ScanTasks failed: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if strings.Contains(tasks[0].Text, "Continuation for task two") {
		t.Errorf("continuation line leaked into task 0: %q", tasks[0].Text)
	}
	if strings.Contains(tasks[1].Text, "Continuation for task two") {
		t.Errorf("continuation line leaked into task 1: %q", tasks[1].Text)
	}
}

func TestMultilineDeleteAndReplace(t *testing.T) {
	tempDir := t.TempDir()
	tasksFile := filepath.Join(tempDir, "tasks.md")

	content := "- [ ] 2026-11-06 14:30 Task one\n  cont one\n  cont two\n- [ ] 2026-11-06 14:40 Task two\n"
	if err := os.WriteFile(tasksFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	task, err := FindTaskBySelector(tasksFile, "Task one")
	if err != nil {
		t.Fatal(err)
	}
	span := strings.Count(task.RawLine, "\n") + 1
	if err := ReplaceLines(tasksFile, task.LineNumber, span, "- [ ] 2026-11-06 14:30 Replaced task\n  new continuation"); err != nil {
		t.Fatalf("ReplaceLines failed: %v", err)
	}
	data, _ := os.ReadFile(tasksFile)
	if strings.Contains(string(data), "cont one") || strings.Contains(string(data), "cont two") {
		t.Errorf("old continuation lines remained after replace: %q", string(data))
	}
	if !strings.Contains(string(data), "Replaced task") || !strings.Contains(string(data), "new continuation") {
		t.Errorf("replacement content missing: %q", string(data))
	}

	// Now delete the replaced multi-line task and ensure the next task remains.
	replaced, err := FindTaskBySelector(tasksFile, "Replaced task")
	if err != nil {
		t.Fatal(err)
	}
	removed, err := DeleteLines(tasksFile, replaced.LineNumber, strings.Count(replaced.RawLine, "\n")+1)
	if err != nil {
		t.Fatalf("DeleteLines failed: %v", err)
	}
	if !strings.Contains(removed, "new continuation") {
		t.Errorf("expected full block removal, got %q", removed)
	}
	data, _ = os.ReadFile(tasksFile)
	if strings.TrimSpace(string(data)) != "- [ ] 2026-11-06 14:40 Task two" {
		t.Errorf("unexpected remaining file: %q", string(data))
	}
}

func TestBlankLineResetsScannerContinuation(t *testing.T) {
	tempDir := t.TempDir()
	tasksFile := filepath.Join(tempDir, "tasks.md")
	journalFile := filepath.Join(tempDir, "journal.md")

	tasksContent := "- [ ] 2026-11-06 14:30 Task one\n  real continuation\n\n  orphan after blank\n- [ ] 2026-11-06 14:40 Task two\n"
	if err := os.WriteFile(tasksFile, []byte(tasksContent), 0644); err != nil {
		t.Fatal(err)
	}
	tasks, err := ScanTasks(tasksFile, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if strings.Contains(tasks[0].Text, "orphan") {
		t.Errorf("blank line did not reset task continuation: %q", tasks[0].Text)
	}
	if !strings.Contains(tasks[0].Text, "real continuation") {
		t.Errorf("real continuation missing: %q", tasks[0].Text)
	}

	journalContent := "- 2026-11-06 14:30 Entry one\n  real continuation\n\n  orphan after blank\n- 2026-11-06 14:40 Entry two\n"
	if err := os.WriteFile(journalFile, []byte(journalContent), 0644); err != nil {
		t.Fatal(err)
	}
	entries, err := ScanEntries(journalFile, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if strings.Contains(entries[0].Text, "orphan") {
		t.Errorf("blank line did not reset entry continuation: %q", entries[0].Text)
	}
}

func TestCheckboxLineNotDoubleCounted(t *testing.T) {
	tempDir := t.TempDir()
	tasksFile := filepath.Join(tempDir, "tasks.md")
	journalFile := filepath.Join(tempDir, "journal.md")

	if err := os.WriteFile(tasksFile, []byte("- [ ] 2026-11-06 14:00 Task #backend\n"), 0644); err != nil {
		t.Fatal(err)
	}
	journalContent := "- [/] 2026-11-06 14:30 Journal checkbox #backend\n- 2026-11-06 14:31 Normal note #docs\n"
	if err := os.WriteFile(journalFile, []byte(journalContent), 0644); err != nil {
		t.Fatal(err)
	}

	entries, err := ScanEntries(journalFile, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Text != "Normal note" {
		t.Fatalf("expected only the plain journal entry, got %+v", entries)
	}

	journalTasks, err := ScanTasks(journalFile, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(journalTasks) != 1 {
		t.Fatalf("expected checkbox line as journal task, got %d", len(journalTasks))
	}

	_, counts, err := CollectTags(tasksFile, journalFile)
	if err != nil {
		t.Fatal(err)
	}
	if counts["#backend"] != 2 {
		t.Errorf("#backend count = %d, want 2", counts["#backend"])
	}
	if counts["#docs"] != 1 {
		t.Errorf("#docs count = %d, want 1", counts["#docs"])
	}
}

func TestCommentSkipping(t *testing.T) {
	tempDir := t.TempDir()
	journalFile := filepath.Join(tempDir, "journal.md")

	content := `<!-- Global comment header -->
- 2026-11-06 14:30 First valid entry
<!-- - 2026-11-06 14:35 Commented out entry -->
- 2026-11-06 14:40 Second valid entry
<!--
multi-line
comment
-->
`
	if err := os.WriteFile(journalFile, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	entries, err := ScanEntries(journalFile, nil)
	if err != nil {
		t.Fatalf("ScanEntries failed: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].Text != "First valid entry" {
		t.Errorf("entry 0 got %q, want 'First valid entry'", entries[0].Text)
	}
	if entries[1].Text != "Second valid entry" {
		t.Errorf("entry 1 got %q, want 'Second valid entry'", entries[1].Text)
	}
}
