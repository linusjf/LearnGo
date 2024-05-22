package main

import (
  "io"
  "os"
  "strings"
)

type rot13Reader struct {
  r io.Reader
}

func rot13(b byte) byte {
  var a byte
  switch {
  case 'a' <= b && b <= 'z':
    a = 'a'
  case 'A' <= b && b <= 'Z':
    a = 'A'
  default:
    return b
  }
  return (b-a+13)%26 + a
}

func (r *rot13Reader) Read(b []byte) (int, error) {
  n, err := r.r.Read(b)
  for i := 0; i < n; i++ {
    b[i] = rot13(b[i])
  }
  return n, err
}

func main() {
  s := strings.NewReader("Lbh penpxrq gur pbqr!")
  r := rot13Reader{s}
  io.Copy(os.Stdout, &r)
}
