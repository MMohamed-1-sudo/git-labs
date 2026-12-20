package main

import "fmt"

func double(n int) int {
	return n * 2
}

func main() {
	result := double(8)
	fmt.Println(result)
}
