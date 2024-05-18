package main

import (
  "example.com/Greetings"
  "fmt"
  "log"
)

func main() {
  // Set properties of the predefined Logger, including
  // the log entry prefix and a flag to disable printing
  // the time, source file, and line number.
  log.SetPrefix("greetings: ")
  log.SetFlags(0)

  // A slice of names.
  names := []string{"Gladys", "Samantha", "Darrin"}

  // Request greeting messages for the names.
  messages, er := greetings.Hellos(names)

  if er != nil {
    log.Fatal(er)
  }
  // If no error was returned, print the returned map of
  // messages to the console.
  fmt.Println(messages)
  // If no error was returned, print the returned message
  // to the console.
  // Get a greeting message and print it.
  msg, errormsg := greetings.Hello("Gladys")
  if errormsg != nil {
    log.Fatal(errormsg)
  }
  fmt.Println(msg)
  // Request a greeting message.
  _, err := greetings.Hello("")
  // If an error was returned, print it to the console and
  // exit the program.
  if err != nil {
    log.Fatal(err)
  }

}
