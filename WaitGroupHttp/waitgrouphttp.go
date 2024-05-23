package main

import (
  "fmt"
  "net/http"
  "sync"
)

func main() {
  var wg sync.WaitGroup
  urls := []string{"http://example1.com", "http://example2.com", "http://example3.com"}

  for _, url := range urls {
    wg.Add(1)

    go func(url string) {
      defer wg.Done()
      _, err := http.Get(url)
      if err != nil {
        fmt.Println("Error fetching URL:", err)
        return
      }
      fmt.Println("Successfully fetched URL:", url)
    }(url)
  }

  // Wait until all HTTP requests are complete
  wg.Wait()
  fmt.Println("All HTTP requests have been processed!")
}
