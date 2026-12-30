package cmd

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"worklog/internal/config"
	"worklog/internal/model"
)

func handlerOutput(t *testing.T, command *cobra.Command, args ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdout")
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	previous := os.Stdout
	os.Stdout = out
	defer func() {
		os.Stdout = previous
		if err := out.Close(); err != nil {
			t.Error(err)
		}
	}()
	runHandler(t, command, args...)
	return readTestFile(t, path)
}

func TestStandupGroupsTasksWithinLookback(t *testing.T) {
	completed := time.Now().AddDate(0, 0, -1).Format(model.TimestampFormat)
	seedCommandVault(t, "- [x] 2001-01-01 10:00 Shipped (done: "+completed+")\n"+
		"- [x] 2001-01-01 10:00 Obsolete\n- [ ] Plan release\n", "- [/] Review patch\n")
	setTestValue(t, &standupDaysFlag, 3)
	setTestValue(t, &standupCopyFlag, false)
	out := handlerOutput(t, standupCmd)
	_, sections, ok := strings.Cut(out, "### ✅ Completed Recently\n")
	want := "- Shipped\n\n### ⚡ Working on Today\n- Review patch\n\n### 📋 Up Next\n- Plan release"
	if !ok || strings.TrimSpace(sections) != want {
		t.Fatalf("unexpected standup report:\n%s", out)
	}
}

func TestSearchCombinesRegexAndTag(t *testing.T) {
	seedCommandVault(t, "- [ ] Deploy API #ops/api\n- [ ] Deploy UI #web\n- [ ] Audit API #ops\n",
		"- DEPLOY DB #ops\n- Deploy site #web\n- Audit DB #ops\n")
	setTestValue(t, &searchJSONFlag, true)
	setTestValue(t, &searchTagFlag, "ops")
	const query = "^deploy\\s"
	var result struct {
		Query   string
		Tasks   []model.Task
		Entries []model.Entry
	}
	if err := json.Unmarshal([]byte(handlerOutput(t, searchCmd, query)), &result); err != nil {
		t.Fatal(err)
	}
	if result.Query != query || len(result.Tasks) != 1 || result.Tasks[0].Text != "Deploy API" ||
		len(result.Entries) != 1 || result.Entries[0].Text != "DEPLOY DB" {
		t.Fatalf("unexpected search results: %+v", result)
	}
}

func TestTagsCountsAcrossFiles(t *testing.T) {
	seedCommandVault(t, "- [ ] Ship #ops #release\n", "- Investigated #ops\n")
	setTestValue(t, &tagsJSONFlag, true)
	type tagCount struct {
		Tag   string
		Count int
	}
	var got []tagCount
	if err := json.Unmarshal([]byte(handlerOutput(t, tagsCmd)), &got); err != nil {
		t.Fatal(err)
	}
	want := []tagCount{{"#ops", 2}, {"#release", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tag counts = %v, want %v", got, want)
	}
}

func TestStatsReportsStatusCountsAndActiveDays(t *testing.T) {
	seedCommandVault(t, "- [x] 2001-01-01 10:00 Shipped #ops\n- [ ] 2001-01-01 11:00 Plan\n"+
		"- [/] 2001-01-02 10:00 Review #docs\n", "- 2001-01-02 12:00 Report #ops\n")
	out := handlerOutput(t, statsCmd)
	lines := make(map[string]bool)
	for _, line := range strings.Split(out, "\n") {
		lines[strings.Join(strings.Fields(line), " ")] = true
	}
	for _, want := range []string{"Active Days: 2", "Journal Entries: 1", "Total Tasks: 3", "• Todo: 1",
		"• Doing: 1", "• Done: 1", "Completion Rate: 33.3%", "Unique Tags: 2", "#ops 2", "#docs 1"} {
		if !lines[want] {
			t.Errorf("missing %q in stats:\n%s", want, out)
		}
	}
}

func TestExportCSVPreservesFields(t *testing.T) {
	seedCommandVault(t, "- [x] 2001-01-01 10:00 Ship, verify (done: 2001-01-02 11:00) #ops\n",
		"- 2001-01-03 12:00 Release notes #docs\n")
	rows, err := csv.NewReader(strings.NewReader(handlerOutput(t, exportCmd, "csv"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"TYPE", "STATUS", "CREATED_AT", "COMPLETED_AT", "TEXT", "TAGS"},
		{"task", "done", "2001-01-01 10:00", "2001-01-02 11:00", "Ship, verify", "#ops"},
		{"journal", "", "2001-01-03 12:00", "", "Release notes", "#docs"},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("export rows = %q, want %q", rows, want)
	}
}

func TestConfigPersistsVaultAndInitializesFiles(t *testing.T) {
	seedCommandVault(t, "", "")
	newVault := filepath.Join(cfg.VaultPath, "new-vault")
	runHandler(t, configCmd, "vault_path", newVault)
	t.Setenv("WORKLOG_DIR", "")
	reloaded, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.PersistedVault != newVault {
		t.Fatalf("persisted vault = %q, want %q", reloaded.PersistedVault, newVault)
	}
	requireFileText(t, reloaded.TasksFilePath(), "")
	requireFileText(t, reloaded.JournalFilePath(), "")
}

func TestMaybeAutoArchivePersistsMonthlyCheck(t *testing.T) {
	const note = "- 2001-01-01 10:00 Past note\n"
	seedCommandVault(t, "", note)
	cfg.LastArchiveCheck = "2000-12"
	before := time.Now().Format("2006-01")
	maybeAutoArchive(searchCmd)
	after := time.Now().Format("2006-01")
	requireFileText(t, cfg.JournalFilePath(), "")
	archive := readTestFile(t, filepath.Join(cfg.ArchiveDirPath(), "2001-01.md"))
	if !strings.Contains(archive, note) {
		t.Fatalf("archive missing journal entry: %q", archive)
	}
	reloaded, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	checkedMonth := reloaded.LastArchiveCheck
	if checkedMonth != before && checkedMonth != after {
		t.Fatalf("persisted check month = %q, expected current month", checkedMonth)
	}

	// A late entry from the same past month should wait for the next check.
	const lateNote = "- 2001-01-02 10:00 Late note\n"
	if err := os.WriteFile(cfg.JournalFilePath(), []byte(lateNote), 0600); err != nil {
		t.Fatal(err)
	}
	cfg = reloaded
	maybeAutoArchive(searchCmd)
	if time.Now().Format("2006-01") == checkedMonth {
		requireFileText(t, cfg.JournalFilePath(), lateNote)
	}
}
