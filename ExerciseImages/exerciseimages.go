package main

import "golang.org/x/tour/pic"
import "image/color"
import "image"

type Image struct {
  width, height int
  colr          uint8
}

func (im Image) ColorModel() color.Model {
  return color.RGBAModel
}

func (im Image) Bounds() image.Rectangle {
  return image.Rect(0, 0, im.width, im.height)
}

func (im Image) At(x, y int) color.Color {
  return color.RGBA{im.colr + uint8(x), im.colr + uint8(y), 255, 255}
}

func main() {
  m := Image{124, 248, 128}
  pic.ShowImage(m)
}
