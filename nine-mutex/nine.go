package main

import (
	"fmt"
	"sync"
)

type post struct {
	views int
	m     sync.Mutex
}

func (p *post) inc(wg *sync.WaitGroup) {
	defer func() {
		wg.Done()
		p.m.Unlock()

	}()

	p.m.Lock()
	p.views += 1

}

func main() {

	var wg sync.WaitGroup

	myPost := post{views: 0}

	for range 100 {
		wg.Add(1)
		go myPost.inc(&wg)
	}

	wg.Wait()
	fmt.Println(myPost.views)

}
