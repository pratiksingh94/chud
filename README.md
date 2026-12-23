# Chud (YOU 🫵)

A CLI and TUI for encoding/decoding **Slow Scan Television** audio :3

built with a custom WAV writer/reader, quadrature I/Q FM demodulator, VIS auto-detection, audio playback, and FFT spectrum/waterfall visualizer

## lil gif
![demo](/asset/demo.gif)

---

## features or some shi
- pure Go SSTV engine, no external DSP libraries
- 6 supported SSTV modes
- automatic VIS (mode) detection + manual mode override too for noisy stuff
- zero-delay FM demodulation, has a complex baseband I/Q mixer at `1750 Hz` with a 4-stage multi-null moving average filter shifted back by its exact integer group to suprrres the `f + 1750 Hz` ripple so it produces mad clear images
- AWGN noise injection with optional `--snr` flag on encoding if you want to benchmark something
- interactive TUI made with bubble Tea, Bubbles, Lip Gloss
- TUI has ansi-half block true-color image preview cuz i thought it would be cool to add 
- live signal tab with a pure-Go radix-2 FFT (`800-2600 Hz`, 2048-sample Hann window)


## supported modes
| Mode | CLI | VIS | Resolution | Color Space | Duration | Sync | Porch | Line Time |
|---|---|---:|---|---|---|---|---|---|
| Martin M1 | `martin-m1` | `44` | `320×256` | RGB | ~116s | `4.862 ms` | `0.572 ms` | `446.446 ms` |
| Martin M2 | `martin-m2` | `40` | `320×256` | RGB | ~60s | `4.862 ms` | `0.572 ms` | `226.798 ms` |
| Scottie S1 | `scottie-s1` | `60` | `320×256` | RGB | ~112s | `9.000 ms` | `1.500 ms` | `428.220 ms` |
| Scottie S2 | `scottie-s2` | `56` | `320×256` | RGB | ~73s | `9.000 ms` | `1.500 ms` | `277.692 ms` |
| Robot 36 | `robot-36` | `8` | `320×240` | YCbCr 4:2:0 | ~38s | `9.000 ms` | `1.500 ms` | `150.000 ms` |
| PD 120 | `pd-120` | `95` | `640×480` | YCbCr (line pair) | ~126s | `20.000 ms` | `2.080 ms` | `508.480 ms` / pair |

_ignore the sync, porch and line time if you arent intersted in how it works on a code level_

all encoders output `44100 Hz` 16-bit signed mono PCM wav.
decoders read the sample rate from the input WAV header.


## requirement
- electricity
- Go
- Optional: TUI audio playback: one of `pw-play`, `paplay`, `aplay`, `ffplay`, `afplay` in `PATH`


## installation

```bash
go install github.com/pratiksingh94/chud/cmd/chud@latest
```
it will be in your Go bin

or just install from Releases page, and then move to your PATH

## build manually

```bash
git clone https://github.com/pratiksingh94/chud.git
cd chud
go build -o chud ./cmd/chud
```
make sure to add it in your path!

or run directly without producing a binary
```bash
go run ./cmd/chud <command> [flags]
```

---

## CLI usage

### Commands Overview

| Command | Description |
|---|---|
| `encode` | encode a PNG/JPEG image into SSTV WAV file |
| `decode` | decode an SSTV wav recording into a PNG image |
| `modes` | list all supported sstv modes |
| `tui` | launch the interactive terminal UI |

### `encode`

```bash
chud encode --mode martin-m1 -i input.png -o output.wav
```

flags:
- `--mode` - encoding mode (default: `martin-m1`)
- `-i`, `--image` - input image path
- `-o`, `--output` - output WAV path
- `--snr` - optional target SNR in dB for adding AWGN (e.g `10`, `5`, `0`)

### decode

auto-detect the mode from VIS header (default):
```bash
chud decode -a recording.wav -o decoded.png
```

or force a specific mode manually:
```bash
chud decode --mode robot-36 -a iss.wav -o iss.png
```

flags:
- `--mode` - decoding mode, or "auto" for VIS detection (default: `auto`)
- `-a`, `--audio` - input WAV file
- `-o`, `--output` - output PNG image

### modes and tui
just run them, they are obvious lol

---

## TUI Keybindings

| Key | Action |
|---|---|
| `1` / `2` / `3` | `4` | switch to Encode / Decode / Modes / Signal tab (when no text input is focused, watch out :3) |
| `Tab` / `Shift-Tab` | Move focus between mode selector, input path, and output path |
| `<-` / `->` (`h` or `l`) | cycle mode on encode or decode tab (when mode selector is focused) |
| `↑` / `↓` (or `k` / `j`) | select a mode on the Modes tab to view its full spec |
| `ctrl+f` | open the file browser |
| `ctrl+p` | play or stop the loaded wav file (drives the live spectrum and waterfall) |
| `Enter` | run encode or decode |
| `Esc` | unfocus input field, cancel tje file browser |
| `q` / `ctrl+c` | quit |

---

made with love n shi