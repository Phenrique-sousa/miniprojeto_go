package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Demo: sensores por 5 segundos")
	RunSensors(5 * time.Second)

	fmt.Println()
	fmt.Println("Demo: workers")
	RunWorkers()
}
