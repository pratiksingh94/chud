package main

import (
	martinm1 "chud/internal/martin_m1"
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {
	// fmt.Println("um hi")

	// modePtr := flag.String("mode", "martin_m1", "da modes")
	// filePtr := flag.String("image", "", "path to input image")
	// outPtr := flag.String("output", "", "path to output wav file")
	// flag.Parse()

	// if *filePtr == "" {
	// 	fmt.Println("image was not provided, do with -image")
	// 	flag.Usage()
	// 	os.Exit(1)
	// }

	// if *outPtr == "" {
	// 	*outPtr = fmt.Sprintf("%s_output.wav", *modePtr)
	// }

	// if *modePtr == "martin_m1" {
	// 	martinm1.Encode(*filePtr, *outPtr)
	// }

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
						Value: "martin_m1",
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

					switch mode {
					case "martin_m1":
						martinm1.Encode(image, output)
					default:
						return fmt.Errorf("oopsie woopsie :3 this mode is NOT available, my lazy ahh only got martin M1 rn twin")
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
						Value: "martin_m1",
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

					switch mode {
					case "martin_m1":
						err := martinm1.Decode(audio, output)
						if err != nil {
							fmt.Println(err.Error())
							os.Exit(1)
						}
					default:
						return fmt.Errorf("lowk idk how to add other modes properly")
					}

					_ = audio
					_ = output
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
