package main

import (
	"fmt"
	"sync"
	"time"
)

type post struct {
	views int
	mu    sync.Mutex
}

func (p *post) inc(wg *sync.WaitGroup) {
	defer wg.Done()

	p.mu.Lock()
	p.views += 1
	p.mu.Unlock()
}

func main() {
	startTime := time.Now()
	var wg sync.WaitGroup
	myPost := post{views: 0}

	count := 1000000

	for i := 0; i < count; i++ {
		wg.Add(1)
		go myPost.inc(&wg)
	}

	wg.Wait()

	fmt.Println(myPost.views)

	fmt.Println("it took", time.Since(startTime), "ms.")
}
