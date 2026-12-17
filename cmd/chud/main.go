package main

import (
	"chud/internal/sstv"
	_ "chud/internal/sstv/modes/martin"
	"context"
	"fmt"
	"os"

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
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					mode := c.String("mode")
					image := c.String("image")
					output := c.String("output")

					if output == "" {
						output = mode + "_output.wav"
					}

					m, ok := sstv.GetMode(mode)
					if !ok {
						return fmt.Errorf("oopsie woopsie :3 this mode is NOT available, my lazy ahh only got martin M1 rn twin")
					}

					if err := m.Encode(image, output); err != nil {
						fmt.Fprintln(os.Stderr, err)
						os.Exit(1)
					}

					return nil
				},
			},
			{
				Name:  "decode",
				Usage: "Decode WAV into an image",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "mode",
						Value: "martin-m1",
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

					m, ok := sstv.GetMode(mode)
					if !ok {
						return fmt.Errorf("lowk idk how to add other modes properly")
					}

					if err := m.Decode(audio, output); err != nil {
						fmt.Println(err.Error())
						os.Exit(1)
					}

					return nil
				},
			},
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}
}
