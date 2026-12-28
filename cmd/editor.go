package cmd

import (
	"os/exec"
	"strings"
)

// editorCommand builds the command that opens file in the user's editor.
// A blank or whitespace-only editor setting falls back to nano instead of
// panicking on an empty argv.
func editorCommand(editor string, file string) *exec.Cmd {
	parts := strings.Fields(editor)
	if len(parts) == 0 {
		parts = []string{"nano"}
	}
	return exec.Command(parts[0], append(parts[1:], file)...)
}
