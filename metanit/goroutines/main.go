package main

import (
	"fmt"
	"sync"
)

func main() {

	wg := sync.WaitGroup{}

	count := 10

	wg.Add(count)

	for i := 1; i <= count; i++ {
		go sum(i, &wg)
	}
	wg.Wait()
	fmt.Println("end")
	//fmt.Scanln()
	//////////////////////////////////////////////////////////////////////////////
	intCh := make(chan int)
	fmt.Println(intCh)

	go func() {
		fmt.Println("sending 5")
		intCh <- 5
		fmt.Println("sending 10")
		intCh <- 10
		fmt.Println("FINISHSSS")
	}()

	//fmt.Println(<-intCh)
	fmt.Println("receiving 5")
	fmt.Println(<-intCh)
	fmt.Println("receiving 10")
	fmt.Println(<-intCh)

}
func sum(n int, wg *sync.WaitGroup) {
	result := 0
	for i := 1; i <= n; i++ {
		result += i
	}
	fmt.Println(n, "-", result)
	//time.Sleep(100)
	wg.Done()
}
