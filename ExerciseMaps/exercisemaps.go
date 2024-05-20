package main

import (
  "golang.org/x/tour/wc"
  "strings"
)

func WordCount(s string) map[string]int {
  fields := strings.Fields(s)
  fieldMap := make(map[string]int)
  for _, v := range fields {
    fieldMap[v] = fieldMap[v] + 1
  }
  return fieldMap
}

func main() {
  wc.Test(WordCount)
}
