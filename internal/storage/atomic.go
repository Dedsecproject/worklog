package storage

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"worklog/internal/model"
)

func filePermOrDefault(filePath string, fallback os.FileMode) os.FileMode {
	if info, err := os.Stat(filePath); err == nil && info.Mode().Perm() != 0 {
		return info.Mode().Perm()
	}
	return fallback
}

func writeFileAtomicWith(filePath string, perm os.FileMode, write func(w io.Writer) error) error {
	dir := filepath.Dir(filePath)
	base := filepath.Base(filePath)

	tempFile, err := os.CreateTemp(dir, base+".*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tempPath := tempFile.Name()
	defer func() {
		_ = tempFile.Close()
		if _, err := os.Stat(tempPath); err == nil {
			_ = os.Remove(tempPath)
		}
	}()

	if err := os.Chmod(tempPath, perm); err != nil {
		return fmt.Errorf("failed setting temp file permissions: %w", err)
	}
	if err := write(tempFile); err != nil {
		return err
	}
	if err := tempFile.Sync(); err != nil {
		return fmt.Errorf("failed syncing temp file: %w", err)
	}
	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("failed closing temp file: %w", err)
	}
	if err := os.Rename(tempPath, filePath); err != nil {
		return fmt.Errorf("failed atomic rename: %w", err)
	}
	return nil
}

// WriteFileAtomic writes data to filePath via temp file + rename with the given permissions.
func WriteFileAtomic(filePath string, data []byte, perm os.FileMode) error {
	return writeFileAtomicWith(filePath, perm, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

// MutateFile streams lines from filePath, applies the mutator, writes to a temp file,
// and atomically replaces the original file.
func MutateFile(filePath string, mutator func(lineNum int, line string) (newLine string, keep bool, err error)) error {
	srcFile, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	srcInfo, _ := srcFile.Stat()
	srcFile.Close()

	origPerm := os.FileMode(0644)
	if srcInfo != nil && srcInfo.Mode().Perm() != 0 {
		origPerm = srcInfo.Mode().Perm()
	}

	return writeFileAtomicWith(filePath, origPerm, func(w io.Writer) error {
		srcFile, err := os.Open(filePath)
		if err != nil {
			return fmt.Errorf("failed to open source file: %w", err)
		}
		defer srcFile.Close()

		scanner := bufio.NewScanner(srcFile)
		scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
		writer := bufio.NewWriter(w)
		lineNum := 0

		for scanner.Scan() {
			lineNum++
			line := scanner.Text()

			newLine, keep, err := mutator(lineNum, line)
			if err != nil {
				return err
			}

			if keep {
				if !strings.HasSuffix(newLine, "\n") {
					newLine += "\n"
				}
				if _, err := writer.WriteString(newLine); err != nil {
					return fmt.Errorf("failed writing to temp file: %w", err)
				}
			}
		}

		if err := scanner.Err(); err != nil {
			return fmt.Errorf("error reading source file: %w", err)
		}

		if err := writer.Flush(); err != nil {
			return fmt.Errorf("failed flushing temp file: %w", err)
		}
		return nil
	})
}

// FindTaskInFiles searches tasksFilePath first, and journalFilePath if not found.
func FindTaskInFiles(tasksFilePath, journalFilePath string, selector string) (*model.Task, error) {
	task, err := FindTaskBySelector(tasksFilePath, selector)
	if err == nil {
		return task, nil
	}
	if journalFilePath != "" && journalFilePath != tasksFilePath {
		jTask, jErr := FindTaskBySelector(journalFilePath, selector)
		if jErr == nil {
			return jTask, nil
		}
	}
	return nil, err
}

// FindTaskBySelector searches for a task matching line number, #number, or text substring.
// If multiple text matches exist, it returns the most recent one (last in file).
func FindTaskBySelector(filePath string, selector string) (*model.Task, error) {
	tasks, err := ScanTasks(filePath, nil)
	if err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return nil, fmt.Errorf("no tasks found")
	}

	cleanSelector := strings.TrimSpace(selector)
	lineTarget := -1

	// Check if selector is #line or plain integer
	trimmedNum := strings.TrimPrefix(cleanSelector, "#")
	if num, err := strconv.Atoi(trimmedNum); err == nil {
		lineTarget = num
	}

	if lineTarget > 0 {
		// Exact line number match (matching line number displayed on terminal)
		for _, t := range tasks {
			if t.LineNumber == lineTarget {
				return t, nil
			}
		}
		return nil, fmt.Errorf("no task found at line %d", lineTarget)
	}

	// Text query search: search case-insensitively
	lowerQuery := strings.ToLower(cleanSelector)
	var matchingTasks []*model.Task
	for _, t := range tasks {
		if strings.Contains(strings.ToLower(t.Text), lowerQuery) || strings.Contains(strings.ToLower(t.RawLine), lowerQuery) {
			matchingTasks = append(matchingTasks, t)
		}
	}

	if len(matchingTasks) == 0 {
		return nil, fmt.Errorf("no task matching %q found", selector)
	}

	// Return the most recent matching task
	return matchingTasks[len(matchingTasks)-1], nil
}

// FindEntryBySelector searches for a journal entry matching line number or text substring.
func FindEntryBySelector(filePath string, selector string) (*model.Entry, error) {
	entries, err := ScanEntries(filePath, nil)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("no journal entries found")
	}

	cleanSelector := strings.TrimSpace(selector)
	lineTarget := -1

	trimmedNum := strings.TrimPrefix(cleanSelector, "#")
	if num, err := strconv.Atoi(trimmedNum); err == nil {
		lineTarget = num
	}

	if lineTarget > 0 {
		for _, e := range entries {
			if e.LineNumber == lineTarget {
				return e, nil
			}
		}
		return nil, fmt.Errorf("no journal entry found at line %d", lineTarget)
	}

	lowerQuery := strings.ToLower(cleanSelector)
	var matchingEntries []*model.Entry
	for _, e := range entries {
		if strings.Contains(strings.ToLower(e.Text), lowerQuery) || strings.Contains(strings.ToLower(e.RawLine), lowerQuery) {
			matchingEntries = append(matchingEntries, e)
		}
	}

	if len(matchingEntries) == 0 {
		return nil, fmt.Errorf("no journal entry matching %q found", selector)
	}

	return matchingEntries[len(matchingEntries)-1], nil
}

// ToggleTask updates the task at targetLineNum to its next status cycle.
func ToggleTask(filePath string, targetLineNum int, now time.Time) (*model.Task, error) {
	var updatedTask *model.Task

	err := MutateFile(filePath, func(lineNum int, line string) (string, bool, error) {
		if lineNum != targetLineNum {
			return line, true, nil
		}

		task, err := model.ParseTask(line, lineNum)
		if err != nil {
			return line, true, fmt.Errorf("line %d is not a valid task: %w", lineNum, err)
		}

		task.Toggle(now)
		updatedTask = task
		return strings.TrimRight(task.Markdown(), "\n"), true, nil
	})

	if err != nil {
		return nil, err
	}
	if updatedTask == nil {
		return nil, fmt.Errorf("task at line %d not found", targetLineNum)
	}

	return updatedTask, nil
}

// DeleteLines removes lineCount lines starting at targetLineNum from filePath.
func DeleteLines(filePath string, targetLineNum, lineCount int) (string, error) {
	if lineCount < 1 {
		lineCount = 1
	}
	var removedLines []string

	err := MutateFile(filePath, func(lineNum int, line string) (string, bool, error) {
		if lineNum >= targetLineNum && lineNum < targetLineNum+lineCount {
			removedLines = append(removedLines, line)
			return "", false, nil
		}
		return line, true, nil
	})

	if err != nil {
		return "", err
	}
	if len(removedLines) == 0 {
		return "", fmt.Errorf("line %d not found", targetLineNum)
	}

	return strings.Join(removedLines, "\n"), nil
}

// ReplaceLines replaces lineCount lines starting at targetLineNum with newLine.
func ReplaceLines(filePath string, targetLineNum, lineCount int, newLine string) error {
	if lineCount < 1 {
		lineCount = 1
	}
	found := false
	err := MutateFile(filePath, func(lineNum int, line string) (string, bool, error) {
		if lineNum == targetLineNum {
			found = true
			return newLine, true, nil
		}
		if lineNum > targetLineNum && lineNum < targetLineNum+lineCount {
			return "", false, nil
		}
		return line, true, nil
	})
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("line %d not found", targetLineNum)
	}
	return nil
}
