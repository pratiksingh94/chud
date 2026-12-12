package main

import (
	martinm1 "chud/internal/martin_m1"
	"flag"
	"fmt"
	"os"
)

func main() {
	fmt.Println("um hi")

	modePtr := flag.String("mode", "martin_m1", "da modes")
	filePtr := flag.String("image", "", "path to input image")
	outPtr := flag.String("output", "", "path to output wav file")
	flag.Parse()

	if *filePtr == "" {
		fmt.Println("image was not provided, do with -image")
		flag.Usage()
		os.Exit(1)
	}

	if *outPtr == "" {
		*outPtr = fmt.Sprintf("%s_output.wav", *modePtr)
	}

	if *modePtr == "martin_m1" {
		martinm1.Encode(*filePtr, *outPtr)
	}

}
