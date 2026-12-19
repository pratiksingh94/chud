package tui

import (
	"chud/internal/dsp"
	"chud/internal/sstv"
	"chud/internal/wav"
	"fmt"
	"image"
	"os"
	"sort"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tab int

const (
	tabEncode tab = iota
	tabDecode
	tabModes
)

type doneMsg struct {
	action     string
	outPath    string
	detected   string
	previewImg image.Image
	err        error
}

type Model struct {
	activeTab tab
	width     int
	height    int

	modes     []string
	modeIndex int

	encIn  textinput.Model
	encOut textinput.Model
	decIn  textinput.Model
	decOut textinput.Model

	focus int // 0 = mode, 1 = input, 2 = output

	busy       bool
	spinner    spinner.Model
	status     string
	errText    string
	previewImg image.Image
}

func NewModel() Model {
	modes := []string{
		"martin-m1",
		"martin-m2",
		"scottie-s1",
		"scottie-s2",
		"robot-36",
		"pd-120",
	}

	sort.Strings(modes)

	encIn := textinput.New()
	encIn.Placeholder = "input.png"
	encIn.CharLimit = 128

	encOut := textinput.New()
	encOut.Placeholder = "out.wav"
	encOut.CharLimit = 128

	decIn := textinput.New()
	decIn.Placeholder = "recording.wav"
	decIn.CharLimit = 128

	decOut := textinput.New()
	decOut.Placeholder = "decoded.png"
	decOut.CharLimit = 128

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))

	return Model{
		activeTab: tabEncode,
		modes:     modes,
		encIn:     encIn,
		encOut:    encOut,
		decIn:     decIn,
		decOut:    decOut,
		spinner:   sp,
		status:    "Idle, pick a mode/file and press Enter",
	}
}

func (m Model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		leftW, _, _, _, _ := m.panelSizes()
		inputW := max(10, leftW-14)
		m.encIn.Width = inputW
		m.encOut.Width = inputW
		m.decIn.Width = inputW
		m.decOut.Width = inputW
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case doneMsg:
		m.busy = false
		if msg.err != nil {
			m.errText = msg.err.Error()
			m.status = fmt.Sprintf("%s failed", msg.action)
		} else {
			m.errText = ""
			if msg.detected != "" {
				m.status = fmt.Sprintf("%s complete (%s) -> %s", msg.action, msg.detected, msg.outPath)
			} else {
				m.status = fmt.Sprintf("%s complete -> %s", msg.action, msg.outPath)
			}

			if msg.previewImg != nil {
				m.previewImg = msg.previewImg
			}
		}

		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if !m.anyInputFocused() {
				return m, tea.Quit
			}
		case "1":
			if !m.anyInputFocused() {
				m.setTab(tabEncode)
				return m, nil
			}
		case "2":
			if !m.anyInputFocused() {
				m.setTab(tabDecode)
				return m, nil
			}
		case "3":
			if !m.anyInputFocused() {
				m.setTab(tabModes)
				return m, nil
			}
		case "tab":
			if m.activeTab != tabModes {
				m.focus = (m.focus + 1) % 3
				m.syncFocus()
				return m, nil
			}
		case "shift+tab":
			if m.activeTab != tabModes {
				m.focus = (m.focus + 2) % 3
				m.syncFocus()
				return m, nil
			}
		case "left", "h":
			if m.focus == 0 && m.activeTab != tabModes {
				m.modeIndex = (m.modeIndex - 1 + len(m.modes)) % len(m.modes)
				return m, nil
			}
		case "right", "l":
			if m.focus == 0 && m.activeTab != tabModes {
				m.modeIndex = (m.modeIndex + 1) % len(m.modes)
				return m, nil
			}
		case "esc":
			m.focus = 0
			m.syncFocus()
			return m, nil
		case "enter":
			if m.busy || m.activeTab == tabModes {
				return m, nil
			}
			return m, m.startJob()
		}
	}

	var cmd tea.Cmd
	if m.activeTab == tabEncode {
		m.encIn, cmd = m.encIn.Update(msg)

		var cmd2 tea.Cmd
		m.encOut, cmd2 = m.encOut.Update(msg)
		return m, tea.Batch(cmd, cmd2)
	}

	if m.activeTab == tabDecode {
		m.decIn, cmd = m.decIn.Update(msg)

		var cmd2 tea.Cmd
		m.decOut, cmd2 = m.decOut.Update(msg)

		return m, tea.Batch(cmd, cmd2)
	}

	return m, nil
}

func (m *Model) setTab(t tab) {
	m.activeTab = t
	m.focus = 0
	m.syncFocus()
}

func (m *Model) anyInputFocused() bool {
	return m.encIn.Focused() || m.encOut.Focused() || m.decIn.Focused() || m.decOut.Focused()
}

func (m *Model) syncFocus() {
	m.encIn.Blur()
	m.encOut.Blur()
	m.decIn.Blur()
	m.decOut.Blur()

	if m.activeTab == tabEncode {
		if m.focus == 1 {
			m.encIn.Focus()
		} else if m.focus == 2 {
			m.encOut.Focus()
		}
	} else if m.activeTab == tabDecode {
		if m.focus == 1 {
			m.decIn.Focus()
		} else if m.focus == 2 {
			m.decOut.Focus()
		}
	}
}

func (m *Model) startJob() tea.Cmd {
	m.busy = true
	m.errText = ""
	if m.activeTab == tabEncode {
		modeName := m.modes[m.modeIndex]
		inPath := m.encIn.Value()
		outPath := m.encOut.Value()

		if outPath == "" {
			outPath = modeName + "_out.wav"
		}

		m.status = fmt.Sprintf("Encoding %s -> %s...", modeName, outPath)

		return func() tea.Msg {
			mode, ok := sstv.GetMode(modeName)
			if !ok {
				return doneMsg{
					action: "Encode",
					err:    fmt.Errorf("mode not registered: %s", modeName),
				}
			}

			if _, _, err := mode.Encode(inPath, outPath); err != nil {
				return doneMsg{action: "Encode", err: err}
			}

			return doneMsg{action: "Encode", outPath: outPath}
		}
	}

	inPath := m.decIn.Value()
	outPath := m.decOut.Value()

	if outPath == "" {
		outPath = "decoded.png"
	}

	m.status = fmt.Sprintf("Decoding %s...", inPath)

	return func() tea.Msg {
		w, err := wav.ReadWAV(inPath)
		if err != nil {
			return doneMsg{action: "Decode", err: err}
		}

		samples, err := w.GetSamples()
		if err != nil {
			return doneMsg{
				action: "Decode",
				err:    err,
			}
		}

		freqs := dsp.EstimateFrequencies(samples, int(w.SampleRate))
		vis, _, err := sstv.DecodeVIS(freqs, float64(w.SampleRate))
		if err != nil {
			return doneMsg{action: "Decode", err: err}
		}

		mode, ok := sstv.GetModeByVIS(vis)
		if !ok {
			return doneMsg{action: "Decode", err: fmt.Errorf("unsupported VIS code: %d", vis)}
		}

		if err := mode.Decode(inPath, outPath, freqs); err != nil {
			return doneMsg{action: "Decode", err: err}
		}

		return doneMsg{
			action:     "Decode",
			outPath:    outPath,
			detected:   fmt.Sprintf("%s / VIS %d", mode.Name(), vis),
			previewImg: loadPreviewImage(outPath),
		}
	}

}

func loadPreviewImage(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return img
}
