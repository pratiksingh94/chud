package tui

import (
	"context"
	"fmt"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

func findPlayer(path string) (string, []string, error) {
	candidates := []struct{
		bin string
		args []string
	}{
		{"pw-play", []string{path}},
		{"paplay", []string{path}},
		{"aplay", []string{"-q", path}},
		{"ffplay", []string{"-nodisp", "-autoexit", "-loglevel", "quiet", path}},
		{"afplay", []string{path}},
	}


	for _, c := range candidates {
		if _, err := exec.LookPath(c.bin); err == nil {
			return c.bin, c.args, nil
		}
	}

	return "", nil, fmt.Errorf("no audio player found (tried pw-play, paplay, aplay, ffplay, afplay)")
}

func playWAVCmd(ctx context.Context, path string) tea.Cmd {
	return func() tea.Msg {
		bin, args, err := findPlayer(path)
		if err != nil {
			return playDoneMsg{err: err}
		}

		cmd := exec.CommandContext(ctx, bin, args...)
		err = cmd.Run()
		if ctx.Err() == context.Canceled {
			return playDoneMsg{stopped: true}
		}

		return playDoneMsg{err: err}
	}
}