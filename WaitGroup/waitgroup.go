package main

import (
  "fmt"
  "sync"
  "time"
)

func main() {
  var wg sync.WaitGroup

  for i := 0; i < 5; i++ {
    wg.Add(1) // Increment the counter for each goroutine

    go func(i int) {
      fmt.Printf("Task %d started\n", i)
      time.Sleep(time.Second * time.Duration(i))
      fmt.Printf("Task %d completed\n", i)
      wg.Done() // Decrement the counter after task completion
    }(i)
  }

  // Wait for all goroutines to finish
  wg.Wait()
  fmt.Println("All tasks have been completed!")
}
