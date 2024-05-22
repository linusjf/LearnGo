package main

import "golang.org/x/tour/tree"
import "fmt"

// Walk walks the tree t sending all values
// from the tree to the channel ch.

func Walk(t *tree.Tree, ch chan int) {
  if t == nil {
    return
  }
  defer close(ch)
  var Walker func(t *tree.Tree)
  Walker = func(t *tree.Tree) {
    if t.Left != nil {
      Walker(t.Left)
    }
    ch <- t.Value
    if t.Right != nil {
      Walker(t.Right)
    }
  }
  Walker(t)
}

// Same determines whether the trees
// t1 and t2 contain the same values.
func Same(t1, t2 *tree.Tree) bool {
  if t1 == nil && t2 == nil {
    return true
  }
  ch1, ch2 := make(chan int), make(chan int)

  go Walk(t1, ch1)
  go Walk(t2, ch2)

  for {
    v1, ok1 := <-ch1
    v2, ok2 := <-ch2

    if v1 != v2 || ok1 != ok2 {
      return false
    }

    if !ok1 {
      return true
    }
  }
}

func main() {
  fmt.Println("1 and 1 same: ", Same(tree.New(1), tree.New(1)))
  fmt.Println("1 and 2 same: ", Same(tree.New(1), tree.New(2)))
  fmt.Println("1 and 2 same: ", Same(nil, nil))
}
