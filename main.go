package main

import (
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
)

func main() {

	imagePathFlag := flag.String("image", "image.png", "Load image")
	yFlag := flag.Int("y", 10, "Size Y")
	xFlag := flag.Int("x", 5, "Size X")

	flag.Parse()

	f, err := os.Open(*imagePathFlag)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		panic(err)
	}

	bounds := img.Bounds()

	for y := bounds.Min.Y; y < bounds.Max.Y; y += *yFlag {
		for x := bounds.Min.X; x < bounds.Max.X; x += *xFlag {
			r, g, b, _ := img.At(x, y).RGBA()

			r, g, b = r>>8, g>>8, b>>8

			fmt.Printf("\033[38;2;%d;%d;%dm█", r, g, b)

		}
		fmt.Println("\033[0m")
	}

}
