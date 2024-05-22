package main

import (
  "fmt"
  "math"
)

type ErrNegativeSqrt float64

func (e ErrNegativeSqrt) Error() string {
  return fmt.Sprint("cannot Sqrt negative number: ", float64(e))
}

const DELTA = 0.0000001

func Sqrt(x float64) (float64, error) {
  if x >= 0 {
    z := x / 2

    step := func() float64 {
      return z - (z*z-x)/(2*z)
    }

    for zz := step(); math.Abs(zz-z) > DELTA; {
      z = zz
      zz = step()
    }
    return z, nil
  }
  return x, ErrNegativeSqrt(x)
}

func main() {
  fmt.Println(Sqrt(2))
  fmt.Println(Sqrt(-2))
  fmt.Println(Sqrt(0))
}
