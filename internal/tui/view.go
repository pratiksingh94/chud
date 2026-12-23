package tui

import (
	"fmt"
	"strings"

	"github.com/pratiksingh94/chud/internal/sstv"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")).Padding(0, 1)

	activeTabStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("212")).Padding(0, 1)
	inactiveTabStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Padding(0, 1)

	panStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Padding(1, 2)
	labelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("117")).Bold(true)

	errStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	dimStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
)

func (m Model) panelSizes() (leftW, rightW, previewW, previewH int, stacked bool) {
	w, h := m.width, m.height
	if w == 0 || h == 0 {
		return 38, 50, 46, 16, false
	}

	if w < 84 {
		innerW := max(24, w-2) // border
		previewW = max(4, innerW-4)
		previewH = max(4, h-18)
		return innerW, innerW, previewW, previewH, true
	}

	leftW = max(34, min(w*38/100, 46))
	rightW = max(30, w-leftW-5) // 2 borders each + 1 col gap
	previewW = max(4, rightW-4) // subtract horizontal padding (2+2)

	reservedH := 11 // outer newlines, header, panel border, status lines
	if m.errText != "" {
		reservedH++
	}
	previewH = max(2, h-reservedH)
	return leftW, rightW, previewW, previewH, false
}

func (m Model) View() string {
	leftW, rightW, previewW, previewH, stacked := m.panelSizes()

	var tabs []string
	for i, name := range []string{"[1] Encode", "[2] Decode", "[3] Modes", "[4] Signal"} {
		if tab(i) == m.activeTab {
			tabs = append(tabs, activeTabStyle.Render(name))
		} else {
			tabs = append(tabs, inactiveTabStyle.Render(name))
		}
	}

	header := lipgloss.JoinHorizontal(lipgloss.Left, titleStyle.Render("chud // SSTV"), strings.Join(tabs, " "))

	var left string
	switch m.activeTab {
	case tabEncode:
		modeLine := fmt.Sprintf("◀ %s ▶", m.modes[m.modeIndex])
		if m.focus == 0 {
			modeLine = labelStyle.Render(modeLine)
		}

		left = panStyle.Width(leftW).Render(strings.Join([]string{
			labelStyle.Render("ENCODE IMAGE -> WAV"),
			fmt.Sprintf("Mode:   %s", modeLine),
			fmt.Sprintf("Input:  %s", m.encIn.View()),
			fmt.Sprintf("Output: %s", m.encOut.View()),
			"",
			dimStyle.Render("Tab: next field | <- / -> : mode"),
			dimStyle.Render("ctrl+f: browser | ctrl+p: play/stop"),
			dimStyle.Render("Enter: run | Esc: unfocus | q: quit"),
		}, "\n"))
	case tabDecode:
		modeLabel := m.decModes[m.decModesIndex]
		if modeLabel == "auto" {
			modeLabel = "auto (VIS)"
		}

		modeLine := fmt.Sprintf("◀ %s ▶", modeLabel)
		if m.focus == 0 {
			modeLine = labelStyle.Render(modeLine)
		}

		left = panStyle.Width(leftW).Render(strings.Join([]string{
			labelStyle.Render("DECODE WAV -> IMAGE (AUTO-VIS)"),
			"",
			fmt.Sprintf("Mode:   %s", modeLine),
			fmt.Sprintf("Audio:  %s", m.decIn.View()),
			fmt.Sprintf("Output: %s", m.decOut.View()),
			"",
			dimStyle.Render("Tab: next field | Enter: decode"),
			dimStyle.Render("ctrl+f: browser | ctrl+p: play/stop"),
			dimStyle.Render("Esc: unfocus | q: quit"),
		}, "\n"))
	case tabModes:
		lines := []string{
			labelStyle.Render("REGISTERED MODES"), "",
		}

		// lines = append(lines,
		// 	"martin-m1   VIS 44  320*256  RGB",
		// 	"martin-m2   VIS 40  320*256  RGB",
		// 	"scottie-s1  VIS 60  320*256  RGB",
		// 	"scottie-s2  VIS 56  320*256  RGB",
		// 	"robot-36    VIS 8   320*240  YCbCr",
		// 	"pd-120      VIS 95  640*480  YCbCr",
		// 	"",
		// 	dimStyle.Render("Press 1 or 2 to switch tabs | q: quit"),
		// )

		for i, mode := range sstv.ListModes() {
			info := mode.Info()
			prefix := "  "
			row := fmt.Sprintf("%-11s VIS %-3d %dx%d", info.Name, info.VIS, info.Width, info.Height)

			if i == m.modeIndex {
				prefix = "-> "
				row = labelStyle.Render(row)
			}

			lines = append(lines, prefix+row)

		}

		lines = append(lines, "", dimStyle.Render("↑/↓: select | 1/2: tabs | q: quit"))
		left = panStyle.Width(leftW).Render(strings.Join(lines, "\n"))

	}

	statusLine := m.status
	if m.busy || m.playing {
		statusLine = m.spinner.View() + " " + statusLine
	}

	rightParts := []string{
		labelStyle.Render("STATUS / PREVIEW"),
		"",
		statusLine,
	}

	if m.errText != "" {
		rightParts = append(rightParts, errStyle.Render("Error: "+m.errText))
	}
	if m.previewImg != nil {
		if p := strings.TrimRight(RenderPreview(m.previewImg, previewW, previewH), "\n"); p != "" {
			rightParts = append(rightParts, "", p)
		}
	}

	if m.pickingFile {
		rightParts = []string{
			labelStyle.Render("SELECT FILE"),
			dimStyle.Render(m.picker.CurrentDirectory),
			"",
			m.picker.View(),
			"",
			dimStyle.Render("↑/↓ : move | ->/Enter: open/select | <- back | Esc: cancel"),
		}
	}

	if m.activeTab == tabModes && !m.pickingFile {
		if info, ok := m.selectedModeInfo(); ok {
			rightParts = []string{renderModeInfo(info)}
		}
	}

	if m.activeTab == tabSignal {
		wfW, specH, wfH := m.signalSize()
		panelW := max(30, m.width-2)
		if m.width == 0 {
			panelW = 82
		}

		if m.pickingFile {
			pickerContent := strings.Join([]string{
				labelStyle.Render("SELECT WAV FILE"),
				dimStyle.Render(m.picker.CurrentDirectory),
				"",
				m.picker.View(),
				"",
				dimStyle.Render("↑/↓: move | ->/Enter: open/select | <-: back | Esc: cancel"),
			}, "\n")

			body := panStyle.Width(panelW).Render(pickerContent)
			return "\n" + header + "\n" + body + "\n"
		}

		statusLine := m.status
		if m.busy || m.playing {
			statusLine = m.spinner.View() + " " + statusLine
		}

		fileLine := dimStyle.Render("no wav loaded, press ctrl+f to pick one")
		if m.signalPath != "" && m.signalSR > 0 {
			dur := float64(len(m.signalSamples)) / float64(m.signalSR)
			fileLine = dimStyle.Render(fmt.Sprintf("%s (%d Hz, %.1fs)", m.signalPath, m.signalSR, dur))
		}

		parts := []string{
			labelStyle.Render("SIGNAL SPECTRUM / WATERFALL (800-2600 Hz)"),
			fileLine,
			statusLine,
		}

		if m.errText != "" {
			parts = append(parts, errStyle.Render("error: "+m.errText))
		}

		parts = append(parts,
			"",
			renderSpectrumBar(m.spectrum, m.peakHold, wfW, specH),
			renderFreqRuler(signalMinHz, signalMaxHz, wfW, []int{1200, 1500, 1900, 2300}),
			"",
			renderWaterfall(m.waterfall, wfW, wfH),
			"",
			dimStyle.Render("ctrl+f: pick WAV | ctrl+p: play/stop | 1/2/3/4: tabs | q: quit"),
		)

		body := panStyle.Width(panelW).Render(strings.Join(parts, "\n"))
		return "\n" + header + "\n" + body + "\n"
	}

	right := panStyle.Width(rightW).Render(strings.Join(rightParts, "\n"))

	var body string
	if stacked {
		body = lipgloss.JoinVertical(lipgloss.Left, left, right)
	} else {
		body = lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)
	}

	return "\n" + header + "\n" + body + "\n"
}

func renderModeInfo(info sstv.ModeInfo) string {
	return strings.Join([]string{
		labelStyle.Render("MODE SPEC: " + info.Name),
		"",
		fmt.Sprintf("VIS Code:   %d", info.VIS),
		fmt.Sprintf("Resolution: %dx%d", info.Width, info.Height),
		fmt.Sprintf("Color:      %s", info.ColorSpace),
		fmt.Sprintf("SampleRate: %d Hz", info.SampleRate),
		fmt.Sprintf("Duration:   ~%ds", info.DurationSec),
		fmt.Sprintf("Sync:       %.3f ms", info.SyncMs),
		fmt.Sprintf("Porch:      %.3f ms", info.PorchMs),
		fmt.Sprintf("Line:       %.3f ms", info.LineMs),
	}, "\n")
}
