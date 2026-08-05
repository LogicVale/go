package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mt sync.RWMutex
	var wg sync.WaitGroup
	num := 100
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(time.Millisecond * 10)
			mt.Lock()
			num += 1
			mt.Unlock()
		}()
	}
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(time.Millisecond * 20)
			mt.RLock()
			fmt.Println(num)
			mt.RUnlock()
		}()
	}
	wg.Wait()
}
