package main

import (
  "fmt"
  "time"
)

func timeIn(name string) time.Time {
  loc, err := time.LoadLocation(name)
  if err != nil {
    panic(err)
  }
  return time.Now().In(loc)
}

func main() {
  var countryTz = "Asia/Kolkata"

  t := timeIn(countryTz)
  switch {
  case t.Hour() < 12:
    fmt.Println("Good morning!")
  case t.Hour() < 17:
    fmt.Println("Good afternoon.")
  default:
    fmt.Println("Good evening.")
  }
}
