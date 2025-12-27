package main

import "fmt"

// Declare the enum `ServerState` having underlying type `int`
type ServerState int

// The possible values for `ServerState` are declared as constants
// The special keyword `iota` autogenerates constant values, in this case starting at 0
const (
	StateIdle ServerState = iota
	StateConnected
	StateError
	StateRetrying
)

// By implementing the `fmt.Stringer` interface, `ServerState` values can be printed
var stateName = map[ServerState]string{
	StateIdle:      "idle",
	StateConnected: "connected",
	StateError:     "error",
	StateRetrying:  "retrying",
}

func (ss ServerState) String() string {
	return stateName[ss]
}

func main() {
	// Even though the underlying type for `ServerState` is `int`,
	// we can not pass an `int` directly in its place
	ns := transition(StateIdle)
	fmt.Println(ns)

	ns2 := transition(ns)
	fmt.Println(ns2)
}

// Emulates a state transition for a server
func transition(s ServerState) ServerState {
	switch s {
	case StateIdle:
		return StateConnected
	case StateConnected, StateRetrying:
		return StateRetrying
	case StateError:
		return StateError
	default:
		panic(fmt.Errorf("unknown state: %s", s))
	}
}
