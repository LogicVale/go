package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(time.Second*4))
	defer cancel()
	wg.Add(1)
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			fmt.Println("主动退出")
			return
		case <-time.After(time.Second * 6):
			fmt.Println("协程任务完成")
		}
	}()
	wg.Wait()
	fmt.Println(ctx.Err())
}
