package main

import "fmt"

func main() {
	services := []string{"auth-api", "payment-api", "notification-api"}

	for _, service := range services {
		fmt.Println("checking service:", service)
	}

}
