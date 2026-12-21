package main

import (
	"github.com/pratiksingh94/chud/internal/dsp"
	"github.com/pratiksingh94/chud/internal/sstv"
	_ "github.com/pratiksingh94/chud/internal/sstv/modes/martin"
	_ "github.com/pratiksingh94/chud/internal/sstv/modes/pd120"
	_ "github.com/pratiksingh94/chud/internal/sstv/modes/robot36"
	_ "github.com/pratiksingh94/chud/internal/sstv/modes/scottie"
	"github.com/pratiksingh94/chud/internal/tui"
	"github.com/pratiksingh94/chud/internal/wav"
	"context"
	"fmt"
	"log"
	"math"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/urfave/cli/v3"
)

func main() {
	app := &cli.Command{
		Name:  "chud",
		Usage: "SSTV encoder and decoder",

		Commands: []*cli.Command{
			{
				Name:  "encode",
				Usage: "encods an image into WAV",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "mode",
						Value: "martin-m1",
						Usage: "encoding mode",
					},
					&cli.StringFlag{
						Name:     "image",
						Aliases:  []string{"i"},
						Required: true,
						Usage:    "input image",
					},
					&cli.StringFlag{
						Name:     "output",
						Aliases:  []string{"o"},
						Required: true,
						Usage:    "output WAV file",
					},
					&cli.Float64Flag{
						Name:  "snr",
						Value: math.Inf(1),
						Usage: "optional target SNR in dB (10, 5, 0, etc)",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					mode := c.String("mode")
					image := c.String("image")
					output := c.String("output")
					snr := c.Float64("snr")

					if output == "" {
						output = mode + "_output.wav"
					}

					m, ok := sstv.GetMode(mode)
					if !ok {
						return fmt.Errorf("oops, this mode is not avaible, use modes command to see avaible modes")
					}

					// if err := m.Encode(image, output); err != nil {
					// 	fmt.Fprintln(os.Stderr, err)
					// 	os.Exit(1)
					// }

					samples, sr, err := m.Encode(image, output)
					if err != nil {
						fmt.Fprintln(os.Stderr, err)
						os.Exit(1)
					}

					if snr != 0 {
						dsp.AddAWGN(samples, snr, 42)
					}

					wav.WriteWAVFile(output, samples, sr)

					return nil
				},
			},
			{
				Name:  "decode",
				Usage: "Decode WAV into an image",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "mode",
						Value: "auto",
						Usage: "decoding mode",
					},
					&cli.StringFlag{
						Name:     "audio",
						Aliases:  []string{"a"},
						Required: true,
						Usage:    "input WAV file",
					},
					&cli.StringFlag{
						Name:     "output",
						Aliases:  []string{"o"},
						Required: true,
						Usage:    "output image",
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					mode := c.String("mode")
					audio := c.String("audio")
					output := c.String("output")

					if output == "" {
						output = mode + "_decoded.wav"
					}

					if mode == "" || mode == "auto" {
						w, err := wav.ReadWAV(audio)
						if err != nil {
							log.Fatal(err)
						}

						samples, err := w.GetSamples()
						if err != nil {
							log.Fatal(err)
						}

						freqs := dsp.EstimateFrequencies(samples, int(w.SampleRate))

						vis, _, err := sstv.DecodeVIS(freqs, float64(w.SampleRate))
						if err != nil {
							log.Fatalf("VIS auto detect failed: %v", err)
						}

						mode, ok := sstv.GetModeByVIS(vis)
						if !ok {
							log.Fatalf("unsupported VIS code: %d", vis)
						}

						fmt.Printf("Detected mode: %s (VIS %d)\n", mode.Name(), vis)

						// todo: gets freqs twice, make function take freq too
						if err := mode.Decode(audio, output, freqs); err != nil {
							log.Fatal(err)
						}

						return nil
					}

					m, ok := sstv.GetMode(mode)
					if !ok {
						return fmt.Errorf("oops, this mode is not avaible, use modes command to see avaible modes")
					}

					if err := m.Decode(audio, output, nil); err != nil {
						fmt.Println(err.Error())
						os.Exit(1)
					}

					return nil
				},
			},
			{
				Name:  "modes",
				Usage: "Lists all the modes available",
				Action: func(ctx context.Context, c *cli.Command) error {
					fmt.Println("These are the modes supported in chud:")

					fmt.Println("- Martin M1  (martin-m1)")
					fmt.Println("- Martin M2  (martin-m2)")
					fmt.Println("- Scottie S1 (scottie-s1)")
					fmt.Println("- Scottie S2 (scottie-s2)")
					fmt.Println("- Robot 36   (robot-36)")
					fmt.Println("- PD 120     (pd-120)")

					return nil
				},
			},
			{
				Name:  "tui",
				Usage: "Opens the TUI (i added this cuz why not)",
				Action: func(ctx context.Context, c *cli.Command) error {
					p := tea.NewProgram(tui.NewModel(), tea.WithAltScreen())
					_, err := p.Run()
					return err
				},
			},
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}
}
