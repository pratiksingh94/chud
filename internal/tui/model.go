package tui

// ugly ahh file
// so i just wanted to try TUI and had no intention of completing
// but it looked SO good i just kept appending to it thinking "oh i wont add too many stuff"
// but my fellas, the file is almost 700 lines now
// so this is a note to myself and anyone who is interested in contributing, pls make this modular 💔
// TODO

import (
	"context"
	"fmt"
	"image"
	"os"
	"time"

	"github.com/pratiksingh94/chud/internal/dsp"
	"github.com/pratiksingh94/chud/internal/sstv"
	"github.com/pratiksingh94/chud/internal/wav"

	"github.com/charmbracelet/bubbles/filepicker"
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
	tabSignal
)

const (
	signalMinHz        = 800.0
	signalMaxHz        = 2600.0
	signalFFTSize      = 2048
	signalTickInterval = 66 * time.Millisecond
)

type signalTickMsg time.Time

func signalTickCmd() tea.Cmd {
	return tea.Tick(signalTickInterval, func(t time.Time) tea.Msg {
		return signalTickMsg(t)
	})
}

type doneMsg struct {
	action     string
	outPath    string
	detected   string
	previewImg image.Image
	err        error
}

type playDoneMsg struct {
	stopped bool
	err     error
}

type Model struct {
	activeTab tab
	width     int
	height    int

	modes         []string
	modeIndex     int
	decModes      []string
	decModesIndex int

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

	pickingFile bool
	picker      filepicker.Model

	playing   bool
	stopAudio context.CancelFunc
	lastWAV   string

	signalSamples []float64
	signalSR      int
	signalPath    string
	playStart     time.Time
	spectrum      []float64
	waterfall     [][]float64
	peakHold      []float64
}

func NewModel() Model {
	// modes := []string{
	// 	"martin-m1",
	// 	"martin-m2",
	// 	"scottie-s1",
	// 	"scottie-s2",
	// 	"robot-36",
	// 	"pd-120",
	// }

	modes := sstv.ModeNames()
	decModes := append([]string{"auto"}, modes...)

	// sort.Strings(modes)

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

	fp := filepicker.New()
	fp.CurrentDirectory, _ = os.Getwd()
	fp.ShowPermissions = false
	fp.AutoHeight = false
	fp.SetHeight(12)

	return Model{
		activeTab: tabEncode,
		modes:     modes,
		decModes:  decModes,
		encIn:     encIn,
		encOut:    encOut,
		decIn:     decIn,
		decOut:    decOut,
		spinner:   sp,
		status:    "Idle, pick a mode/file and press Enter",
		picker:    fp,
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
		leftW, _, _, previewH, _ := m.panelSizes()
		inputW := max(10, leftW-14)
		m.encIn.Width = inputW
		m.encOut.Width = inputW
		m.decIn.Width = inputW
		m.decOut.Width = inputW
		m.picker.SetHeight(max(5, previewH))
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

			if msg.action == "Encode" {
				m.lastWAV = msg.outPath
			}

			if msg.previewImg != nil {
				m.previewImg = msg.previewImg
			}
		}

		return m, nil
	case playDoneMsg:
		m.playing = false
		m.stopAudio = nil

		if msg.err != nil {
			m.errText = msg.err.Error()
			m.status = "Playback failed"
		} else if msg.stopped {
			m.status = "Playback stopped"
		} else {
			m.status = "Playback finished"
		}

		return m, nil

	case signalTickMsg:
		if !m.playing || len(m.signalSamples) == 0 || m.signalSR <= 0 {
			return m, nil
		}

		pos := int(time.Since(m.playStart).Seconds() * float64(m.signalSR))
		end := min(pos+signalFFTSize, len(m.signalSamples))

		if pos >= len(m.signalSamples) {
			return m, signalTickCmd()
		}

		wfW, _, wfH := m.signalSize()
		row := dsp.BandSpectrum(m.signalSamples[pos:end], m.signalSR, signalFFTSize, signalMinHz, signalMaxHz, wfW)
		m.spectrum = row

		if len(m.peakHold) != len(row) {
			m.peakHold = make([]float64, len(row))
		}

		for i, v := range row {
			decayed := m.peakHold[i] * 0.94
			if v > decayed {
				m.peakHold[i] = v
			} else {
				m.peakHold[i] = decayed
			}
		}

		maxRows := max(8, wfH*2)
		m.waterfall = append([][]float64{row}, m.waterfall...)
		if len(m.waterfall) > maxRows {
			m.waterfall = m.waterfall[:maxRows]
		}

		return m, signalTickCmd()
	}

	if m.pickingFile {
		if km, ok := msg.(tea.KeyMsg); ok {
			switch km.String() {
			case "esc", "q":
				m.pickingFile = false
				return m, nil
			case "ctrl+c":
				m.stopPlayback()
				return m, tea.Quit
			}
		}

		var cmd tea.Cmd
		m.picker, cmd = m.picker.Update(msg)

		if didSelect, path := m.picker.DidSelectFile(msg); didSelect {
			if m.activeTab == tabEncode {
				m.encIn.SetValue(path)
			} else if m.activeTab == tabDecode {
				m.decIn.SetValue(path)
			} else {
				m.stopPlayback()
				if err := m.loadSignalWav(path); err != nil {
					m.errText = err.Error()
					m.status = "failed to load WAV"
				} else {
					m.errText = ""
					m.errText = ""
					dur := float64(len(m.signalSamples)) / float64(m.signalSR)
					m.status = fmt.Sprintf("Loaded %s (%d Hz, %.1fs)", path, m.signalSR, dur)
				}
			}

			m.pickingFile = false
			return m, nil
		}

		if didSelect, path := m.picker.DidSelectDisabledFile(msg); didSelect {
			m.errText = path + " is not a supported file type"
			return m, cmd
		}

		return m, cmd
	}

	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "ctrl+c", "q":
			if !m.anyInputFocused() {
				m.stopPlayback()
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
		case "4":
			if !m.anyInputFocused() {
				m.setTab(tabSignal)
				return m, nil
			}
		case "tab":
			if m.activeTab != tabModes && m.activeTab != tabSignal {
				m.focus = (m.focus + 1) % 3
				m.syncFocus()
				return m, nil
			}
		case "shift+tab":
			if m.activeTab != tabModes && m.activeTab != tabSignal {
				m.focus = (m.focus + 2) % 3
				m.syncFocus()
				return m, nil
			}
		case "left", "h":
			if m.focus == 0 && m.activeTab != tabModes && m.activeTab != tabSignal {
				if m.activeTab == tabEncode {
					m.modeIndex = (m.modeIndex - 1 + len(m.modes)) % len(m.modes)
					return m, nil
				}
				if m.activeTab == tabDecode {
					m.decModesIndex = (m.decModesIndex - 1 + len(m.decModes)) % len(m.decModes)
					return m, nil
				}
			}
		case "right", "l":
			if m.focus == 0 && m.activeTab != tabModes && m.activeTab != tabSignal {
				if m.activeTab == tabEncode {
					m.modeIndex = (m.modeIndex + 1) % len(m.modes)
					return m, nil
				}
				if m.activeTab == tabDecode {
					m.decModesIndex = (m.decModesIndex + 1) % len(m.decModes)
					return m, nil
				}
			}
		case "up", "k":
			if m.activeTab == tabModes && len(m.modes) > 0 {
				m.modeIndex = (m.modeIndex - 1 + len(m.modes)) % len(m.modes)
				return m, nil
			}
		case "down", "j":
			if m.activeTab == tabModes && len(m.modes) > 0 {
				m.modeIndex = (m.modeIndex + 1) % len(m.modes)
				return m, nil
			}
		case "esc":
			m.focus = 0
			m.syncFocus()
			return m, nil
		case "enter":
			if m.busy || m.activeTab == tabModes || m.activeTab == tabSignal {
				return m, nil
			}
			return m, m.startJob()
		case "ctrl+f":
			if m.activeTab != tabModes && !m.busy {
				m.pickingFile = true
				if m.activeTab == tabEncode {
					m.picker.AllowedTypes = []string{".png", ".jpg", ".jpeg"}
				} else {
					m.picker.AllowedTypes = []string{".wav"}
				}

				return m, m.picker.Init()
			}
		case "ctrl+p":
			if m.playing {
				m.stopPlayback()
				return m, nil
			}
			path := m.currentWAVPath()
			if path == "" {
				m.errText = "No WAV file selected"
				return m, nil
			}
			if m.signalPath != path || len(m.signalSamples) == 0 {
				if err := m.loadSignalWav(path); err != nil {
					m.errText = err.Error()
					m.status = "failed to load wav"
					return m, nil
				}
			}
			ctx, cancel := context.WithCancel(context.Background())
			m.playing = true
			m.stopAudio = cancel
			m.playStart = time.Now()
			m.errText = ""
			m.status = fmt.Sprintf("Playing %s...", path)
			return m, tea.Batch(playWAVCmd(ctx, path), signalTickCmd())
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

func (m *Model) stopPlayback() {
	if m.stopAudio != nil {
		m.stopAudio()
		m.stopAudio = nil
	}
	m.playing = false
}

func (m Model) signalSize() (wfW, specH, wfH int) {
	w, h := m.width, m.height
	if w == 0 || h == 0 {
		return 76, 5, 10
	}
	wfW = max(24, w-6) // border (2) + horizontal padding (4)
	specH = 5
	wfH = max(4, h-15-specH) // header, panel chrome, spectrum bar, ruler, hints
	return wfW, specH, wfH
}

func (m Model) currentWAVPath() string {
	if m.activeTab == tabDecode {
		return m.decIn.Value()
	}
	if m.activeTab == tabSignal && m.signalPath != "" {
		return m.signalPath
	}
	if m.lastWAV != "" {
		return m.lastWAV
	}
	if m.decIn.Value() != "" {
		return m.decIn.Value()
	}
	return m.encOut.Value()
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

			samples, sr, err := mode.Encode(inPath, outPath)
			if err != nil {
				return doneMsg{action: "Encode", err: err}
			}

			if err := wav.WriteWAVFile(outPath, samples, sr); err != nil {
				return doneMsg{action: "Encode", err: err}
			}

			return doneMsg{action: "Encode", outPath: outPath}
		}
	}

	selectedMode := m.decModes[m.decModesIndex]
	inPath := m.decIn.Value()
	outPath := m.decOut.Value()

	if outPath == "" {
		outPath = "decoded.png"
	}

	m.status = fmt.Sprintf("Decoding %s (%s)...", inPath, selectedMode)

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

		var mode sstv.Mode
		var label string
		var ok bool

		if selectedMode == "auto" {
			vis, _, err := sstv.DecodeVIS(freqs, float64(w.SampleRate))
			if err != nil {
				return doneMsg{action: "Decode", err: err}
			}

			mode, ok = sstv.GetModeByVIS(vis)
			if !ok {
				return doneMsg{action: "Decode", err: fmt.Errorf("unsupported VIS code: %d", vis)}
			}
			label = fmt.Sprintf("%s / VIS %d", mode.Name(), vis)
		} else {
			mode, ok = sstv.GetMode(selectedMode)
			if !ok {
				return doneMsg{action: "Decode", err: fmt.Errorf("mode not registered: %s", selectedMode)}
			}

			label = mode.Name()
		}

		if err := mode.Decode(inPath, outPath, freqs); err != nil {
			return doneMsg{action: "Decode", err: err}
		}

		return doneMsg{
			action:     "Decode",
			outPath:    outPath,
			detected:   label,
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

func (m Model) selectedModeInfo() (sstv.ModeInfo, bool) {
	var name string
	switch m.activeTab {
	case tabEncode, tabModes:
		if len(m.modes) == 0 {
			return sstv.ModeInfo{}, false
		}

		name = m.modes[m.modeIndex]

	case tabDecode:
		if len(m.decModes) == 0 {
			return sstv.ModeInfo{}, false
		}

		name = m.decModes[m.decModesIndex]
		if name == "auto" {
			return sstv.ModeInfo{}, false

		}
	}

	mode, ok := sstv.GetMode(name)
	if !ok {
		return sstv.ModeInfo{}, false
	}

	return mode.Info(), true
}

func (m *Model) loadSignalWav(path string) error {
	w, err := wav.ReadWAV(path)
	if err != nil {
		return err
	}

	samples, err := w.GetSamples()
	if err != nil {
		return err
	}

	m.signalSamples = samples
	m.signalSR = int(w.SampleRate)
	m.signalPath = path
	m.waterfall = nil
	m.spectrum = nil
	m.peakHold = nil

	return nil
}
