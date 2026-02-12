package main

import "fmt"

func sum(a int, b int, ch chan int) {
	result := a + b
	ch <- result
}
func main() {
	ch := make(chan int)

	go sum(34, 31, ch)
	result := <-ch
	fmt.Println("Сумма", result)
}
