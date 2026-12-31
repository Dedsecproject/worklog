package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"worklog/internal/config"
	"worklog/internal/model"
)

func setupReportVault(t *testing.T) {
	t.Helper()
	cfg = &config.Config{VaultPath: t.TempDir()}
	ts := time.Now().Format("2006-01-02 15:04")
	tasksContent := fmt.Sprintf("- [ ] %s Fix auth #backend\n", ts)
	journalContent := fmt.Sprintf("- [/] %s Review auth #backend\n- %s Normal auth note #docs\n", ts, ts)
	if err := os.WriteFile(cfg.TasksFilePath(), []byte(tasksContent), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg.JournalFilePath(), []byte(journalContent), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestSearchTagsStatsExportWithJournalCheckbox(t *testing.T) {
	setupReportVault(t)

	oldSearchJSON := searchJSONFlag
	searchJSONFlag = true
	defer func() { searchJSONFlag = oldSearchJSON }()
	out := captureStdout(t, func() error {
		return searchCmd.RunE(searchCmd, []string{"auth"})
	})
	var searchResult struct {
		Query   string         `json:"query"`
		Entries []*model.Entry `json:"entries"`
		Tasks   []*model.Task  `json:"tasks"`
	}
	if err := json.Unmarshal([]byte(out), &searchResult); err != nil {
		t.Fatalf("failed decoding search JSON: %v\n%s", err, out)
	}
	if len(searchResult.Entries) != 1 {
		t.Errorf("search entries = %d, want 1: %+v", len(searchResult.Entries), searchResult.Entries)
	}
	if len(searchResult.Tasks) != 2 {
		t.Errorf("search tasks = %d, want 2: %+v", len(searchResult.Tasks), searchResult.Tasks)
	}

	oldTagsJSON := tagsJSONFlag
	tagsJSONFlag = true
	defer func() { tagsJSONFlag = oldTagsJSON }()
	out = captureStdout(t, func() error {
		return tagsCmd.RunE(tagsCmd, nil)
	})
	var tagStats []struct {
		Tag   string `json:"tag"`
		Count int    `json:"count"`
	}
	if err := json.Unmarshal([]byte(out), &tagStats); err != nil {
		t.Fatalf("failed decoding tags JSON: %v\n%s", err, out)
	}
	tagCounts := make(map[string]int)
	for _, stat := range tagStats {
		tagCounts[stat.Tag] = stat.Count
	}
	if tagCounts["#backend"] != 2 || tagCounts["#docs"] != 1 {
		t.Errorf("unexpected tag counts: %v", tagCounts)
	}

	out = captureStdout(t, func() error {
		return statsCmd.RunE(statsCmd, nil)
	})
	if !strings.Contains(out, "Journal Entries:      1") || !strings.Contains(out, "Total Tasks:          2") {
		t.Errorf("stats output wrong:\n%s", out)
	}

	out = captureStdout(t, func() error {
		return exportCmd.RunE(exportCmd, []string{"json"})
	})
	var payload struct {
		Tasks   []*model.Task  `json:"tasks"`
		Journal []*model.Entry `json:"journal"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("failed decoding export JSON: %v\n%s", err, out)
	}
	if len(payload.Tasks) != 2 || len(payload.Journal) != 1 {
		t.Errorf("export counts tasks=%d journal=%d, want 2/1", len(payload.Tasks), len(payload.Journal))
	}

	out = captureStdout(t, func() error {
		return exportCmd.RunE(exportCmd, []string{"csv"})
	})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 4 {
		t.Errorf("expected CSV header + 3 rows, got %d lines:\n%s", len(lines), out)
	}
}

func TestConfigCommandUpdatesAndQueries(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	vaultPath := filepath.Join(tmpDir, "vault")
	t.Setenv("WORKLOG_CONFIG", configPath)
	if err := os.WriteFile(configPath, []byte(fmt.Sprintf(`{"vault_path":%q}`, vaultPath)), 0644); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	cfg = loaded

	captureStdout(t, func() error {
		return configCmd.RunE(configCmd, []string{"editor", "vim"})
	})
	if cfg.DefaultEditor != "vim" {
		t.Errorf("editor = %q, want vim", cfg.DefaultEditor)
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"default_editor": "vim"`) || !strings.Contains(string(data), vaultPath) {
		t.Errorf("config file not updated safely: %s", string(data))
	}

	out := captureStdout(t, func() error {
		return configCmd.RunE(configCmd, []string{"editor"})
	})
	if strings.TrimSpace(out) != "vim" {
		t.Errorf("config query = %q, want vim", out)
	}
}
