package terminal

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// feedCommand feeds a shell's prompt number n, its command, which prints lines
// lines, and its exit code, n modulo 256.
func feedCommand(term *Terminal, n, lines int) {
	term.Feed(fmt.Appendf(nil, "%scmd%d\r\n\x1b]133;C\a%s\x1b]133;D;%d\a", promptText(n), n, strings.Repeat("out\r\n", lines), n%256))
}

func promptText(n int) string { return fmt.Sprintf("\x1b]133;A\ap%d$ \x1b]133;B\a", n) }

// checkMarks reports the marks that are not on the row of their own command,
// and returns the commands, "" for one still at its prompt.
func checkMarks(t *testing.T, term *Terminal) []string {
	t.Helper()
	var commands []string
	for _, m := range term.CommandMarks() {
		commands = append(commands, m.Command)
		term.mu.Lock()
		text, _ := term.term.ScreenRowText(m.Row)
		term.mu.Unlock()
		if row := string(text); m.Command != "" && !strings.HasSuffix(strings.TrimSpace(row), " "+m.Command) || !strings.HasPrefix(row, "p") {
			t.Errorf("mark %+v is on row %q", m, row)
		}
		if m.Command != "" && m.Command != fmt.Sprintf("cmd%d", m.ExitCode) {
			t.Errorf("mark %+v has another command's exit code", m)
		}
	}
	return commands
}

func TestCommandMarksAfterErasedPrompts(t *testing.T) {
	term := protocolTerminal(t, Options{})
	term.Resize(40, 8)
	for n := range 3 {
		feedCommand(term, n+1, 4)
	}
	term.Feed([]byte(promptText(4)))
	term.Feed([]byte("\x1b[H\x1b[J" + promptText(4)))
	if got := checkMarks(t, term); !slices.Equal(got, []string{"cmd1", "cmd2", ""}) {
		t.Errorf("after a clear: %q", got)
	}
	// A new prompt on an erased one's row does not bring that back.
	feedCommand(term, 5, 0)
	term.Feed([]byte("\x1b[H\x1b[J"))
	feedCommand(term, 6, 0)
	feedCommand(term, 7, 0)
	if got := checkMarks(t, term); !slices.Equal(got, []string{"cmd1", "cmd2", "cmd6", "cmd7"}) {
		t.Errorf("after prompts on the cleared rows: %q", got)
	}
}

func TestCommandMarksAfterRedrawnPrompt(t *testing.T) {
	term := protocolTerminal(t, Options{})
	term.Resize(40, 8)
	for n := range 3 {
		feedCommand(term, n+1, 2)
	}
	term.Feed([]byte(promptText(4)))
	for range 3 {
		term.Feed([]byte("\r\x1b[J" + promptText(4)))
	}
	if got := checkMarks(t, term); !slices.Equal(got, []string{"cmd1", "cmd2", "cmd3", ""}) {
		t.Errorf("after redraws: %q", got)
	}
}

// TestCommandMarksCostPerPrompt checks that a prompt takes no longer after
// thousands of them, as it did when each looked at every row.
func TestCommandMarksCostPerPrompt(t *testing.T) {
	term := protocolTerminal(t, Options{Scrollback: 100 << 20})
	term.Resize(80, 24)
	n := 0
	batch := func() time.Duration {
		best := time.Hour
		for range 5 {
			start := time.Now()
			for range 40 {
				feedCommand(term, n, 9)
				n++
			}
			best = min(best, time.Since(start))
		}
		return best
	}
	first := batch()
	for n < 2*refBlocks {
		feedCommand(term, n, 9)
		n++
	}
	if last := batch(); last > 10*first {
		t.Errorf("40 commands take %v after %d, %v at first", last, n, first)
	}
	if marks := term.CommandMarks(); len(marks) != n || marks[0].Command != "cmd0" {
		t.Errorf("%d marks after %d commands", len(marks), n)
	}
}
