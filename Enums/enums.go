package main

import "fmt"

type ServerState int

const (
  StateIdle = iota
  StateConnected
  StateError
  StateRetrying
)

var stateName = map[ServerState]string{
  StateIdle:      "idle",
  StateConnected: "connected",
  StateError:     "error",
  StateRetrying:  "retrying",
}

func (ss ServerState) String() string {
  return stateName[ss]
}

type ByteSize float64

const (
  _           = iota // ignore first value by assigning to blank identifier
  KB ByteSize = 1 << (10 * iota)
  MB
  GB
  TB
  PB
  EB
  ZB
  YB
)

func (b ByteSize) String() string {
  switch {
  case b >= YB:
    return fmt.Sprintf("%.2f YB", b/YB)
  case b >= ZB:
    return fmt.Sprintf("%.2f ZB", b/ZB)
  case b >= EB:
    return fmt.Sprintf("%.2f EB", b/EB)
  case b >= PB:
    return fmt.Sprintf("%.2f PB", b/PB)
  case b >= TB:
    return fmt.Sprintf("%.2f TB", b/TB)
  case b >= GB:
    return fmt.Sprintf("%.2f GB", b/GB)
  case b >= MB:
    return fmt.Sprintf("%.2f MB", b/MB)
  case b >= KB:
    return fmt.Sprintf("%.2f KB", b/KB)
  }
  return fmt.Sprintf("%.2f Bytes", b)
}

func main() {
  ns := transition(StateIdle)
  fmt.Println(ns)

  ns2 := transition(ns)
  fmt.Println(ns2)

  ns3 := transition(StateRetrying)
  fmt.Println(ns3)

  size := ByteSize(45678.44)
  fmt.Println(size)
}

func transition(s ServerState) ServerState {
  switch s {
  case StateIdle:
    return StateConnected
  case StateConnected, StateRetrying:

    return StateIdle
  case StateError:
    return StateError
  default:
    panic(fmt.Errorf("unwknown state: %s", s))
  }

}
