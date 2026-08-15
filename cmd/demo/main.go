package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go58/probe"
	"example.com/go58/breaker"
)

func main() {
	v := probe.CircuitProbe{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := breaker.Process(context.Background(), []probe.CircuitProbe{v}, func(got probe.CircuitProbe) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
