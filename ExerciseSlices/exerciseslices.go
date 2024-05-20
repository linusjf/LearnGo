package main

import "fmt"
import "golang.org/x/tour/pic"

func main() {

  f := func(dx, dy int) [][]uint8 {
    ss := make([][]uint8, dy)
    for y := 0; y < dy; y++ {
      s := make([]uint8, dx)
      for x := 0; x < dx; x++ {
        s[x] = uint8((x + y) / 2)
      }
      ss[y] = s
    }
    return ss
  }

  g := func(dx, dy int) [][]uint8 {
    ss := make([][]uint8, dy)
    for y := 0; y < dy; y++ {
      s := make([]uint8, dx)
      for x := 0; x < dx; x++ {
        s[x] = uint8(x * y)
      }
      ss[y] = s
    }
    return ss
  }

  h := func(dx, dy int) [][]uint8 {
    ss := make([][]uint8, dy)
    for y := 0; y < dy; y++ {
      s := make([]uint8, dx)
      for x := 0; x < dx; x++ {
        s[x] = uint8(x ^ y)
      }
      ss[y] = s
    }
    return ss
  }

  pic.Show(f)
  fmt.Println("")
  pic.Show(g)
  fmt.Println("")
  pic.Show(h)

}
