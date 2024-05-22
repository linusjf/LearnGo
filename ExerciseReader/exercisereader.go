package main

import "golang.org/x/tour/reader"

type MyReader struct{}

func (reader MyReader) Read(b []byte) (int, error) {
  return copy(b[0:1], "A"), nil
}

func main() {
  reader.Validate(MyReader{})
}
