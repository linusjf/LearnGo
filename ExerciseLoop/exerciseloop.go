package main

import (
  "fmt"
  "math"
)

const DELTA = 0.0000001

func Sqrt(x float64) (z float64) {
  z = x / 2

  step := func() float64 {
    return z - (z*z-x)/(2*z)
  }

  for zz := step(); math.Abs(zz-z) > DELTA; {
    z = zz
    zz = step()
  }
  return
}

func main() {
  fmt.Println(Sqrt(2))
  fmt.Println(math.Sqrt(2))
  fmt.Println(Sqrt(500))
  fmt.Println(math.Sqrt(500))
}
