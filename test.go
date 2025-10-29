package main

import (
	"fmt"
	"time"
)

func Producer(in string) chan string {

	out := make(chan string)
	go func() {
		out <- in
		time.Sleep(1 * time.Second)
		close(out)
	}()
	return out

}

func fanin(ch ...chan string) chan string {

	out := make(chan string)

	for _, chvalue := range ch {
		ch := chvalue
		go func() {
			for v := range ch {
				out <- v
			}
		}()
	}
	close(out)

	return out

}

func main() {

	out := fanin(Producer("producer-1"), Producer("producer-2"))

	for val := range out {
		fmt.Printf("fan-in=%v\n", val)
	}

}
