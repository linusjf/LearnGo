package main

import (
  "fmt"

  "example.com/Greetings"
)

func main() {
  // Get a greeting message and print it.
  message := greetings.Hello("Gladys")
  fmt.Println(message)
}
