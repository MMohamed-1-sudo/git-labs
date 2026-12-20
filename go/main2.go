package main

import "fmt"

func main() {
	ports := []int{80, 443, 8080, 5432}
	for _, port := range ports {
		if port == 443 {
			fmt.Println(port, "is HTTPS")
		} else {
			fmt.Println(port, "is not HTTPS")
		}
	}
}