package cmd

import "testing"

func TestEditorCommandWhitespaceFallsBackToNano(t *testing.T) {
	for _, editor := range []string{"", "   ", "\t \n"} {
		cmd := editorCommand(editor, "/tmp/f.md")
		if cmd.Args[0] != "nano" || cmd.Args[len(cmd.Args)-1] != "/tmp/f.md" {
			t.Errorf("editor %q: got args %v, want nano with file last", editor, cmd.Args)
		}
	}
}

func TestEditorCommandKeepsArgs(t *testing.T) {
	cmd := editorCommand("code --wait", "/tmp/f.md")
	want := []string{"code", "--wait", "/tmp/f.md"}
	if len(cmd.Args) != len(want) {
		t.Fatalf("got %v, want %v", cmd.Args, want)
	}
	for i := range want {
		if cmd.Args[i] != want[i] {
			t.Fatalf("got %v, want %v", cmd.Args, want)
		}
	}
}
