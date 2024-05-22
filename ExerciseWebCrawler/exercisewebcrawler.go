package main

import (
  "fmt"
  "math/rand"
  "sync"
  "time"
)

type SafeCounter struct {
  v   map[string]bool
  mux sync.Mutex
}

type Fetcher interface {
  // Fetch returns the body of URL and
  // a slice of URLs found on that page.
  Fetch(url string) (body string, urls []string, err error)
}

var cnt SafeCounter = SafeCounter{v: make(map[string]bool)}

func (cnt *SafeCounter) urlAlreadyDownloaded(url string, exit chan bool) bool {
  cnt.mux.Lock()
  _, ok := cnt.v[url]
  if ok == false {
    cnt.v[url] = true
    cnt.mux.Unlock()
    return false
  } else {
    exit <- true
    cnt.mux.Unlock()
    return true
  }
}

// Crawl uses fetcher to recursively crawl
// pages starting with url, to a maximum of depth.
func Crawl(url string, depth int, fetcher Fetcher, exit chan bool) {
  if depth <= 0 {
    exit <- true
    return
  }

  if cnt.urlAlreadyDownloaded(url, exit) {
    return
  }
  body, urls, err := fetcher.Fetch(url)
  if err != nil {
    fmt.Println(err)
    exit <- true
    return
  }
  fmt.Printf("found: %s %q\n", url, body)

  e := make(chan bool)
  defer close(e)
  for _, u := range urls {
    go Crawl(u, depth-1, fetcher, e)
  }

  // wait for all child gorountines to exit
  for i := 0; i < len(urls); i++ {
    <-e
  }
  exit <- true
}

func main() {
  exit := make(chan bool)
  defer close(exit)
  go Crawl("https://golang.org/", 4, fetcher, exit)
  <-exit
}

// fakeFetcher is Fetcher that returns canned results.
type fakeFetcher map[string]*fakeResult

type fakeResult struct {
  body string
  urls []string
}

func (f fakeFetcher) Fetch(url string) (string, []string, error) {
  rand.Seed(time.Now().UnixNano())
  n := rand.Intn(500) // n will be between 0 and 500
  time.Sleep(time.Duration(n) * time.Millisecond)
  if res, ok := f[url]; ok {
    return res.body, res.urls, nil
  }
  return "", nil, fmt.Errorf("not found: %s", url)
}

// fetcher is a populated fakeFetcher.
var fetcher = fakeFetcher{
  "https://golang.org/": &fakeResult{
    "The Go Programming Language",
    []string{
      "https://golang.org/pkg/",
      "https://golang.org/cmd/",
    },
  },
  "https://golang.org/pkg/": &fakeResult{
    "Packages",
    []string{
      "https://golang.org/",
      "https://golang.org/cmd/",
      "https://golang.org/pkg/fmt/",
      "https://golang.org/pkg/os/",
    },
  },
  "https://golang.org/pkg/fmt/": &fakeResult{
    "Package fmt",
    []string{
      "https://golang.org/",
      "https://golang.org/pkg/",
    },
  },
  "https://golang.org/pkg/os/": &fakeResult{
    "Package os",
    []string{
      "https://golang.org/",
      "https://golang.org/pkg/",
    },
  },
}
