package main

import (
	"fmt"
	"time"
)

func main() {
	// 1. Create an unbuffered channel for strings
	messages := make(chan string)

	// 2. Start a goroutine to send data into the channel
	go func() {
		time.Sleep(1 * time.Second)
		messages <- "ping" // Send value to channel (blocks until received)
	}()

	// 3. Receive the value in the main goroutine (blocks until sent)
	msg := <-messages
	fmt.Println("Received:", msg)
}
