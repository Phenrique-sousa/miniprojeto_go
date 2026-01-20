package main

import (
	"fmt"
	"sync"
)

func worker(id int, jobs <-chan int, results chan<- int) {
	for n := range jobs {
		results <- n * n
	}
}

func RunWorkers() {
	fmt.Println("Iniciando workers")
	jobs := make(chan int)
	results := make(chan int)

	go func() {
		worker(1, jobs, results)
		close(results)
	}()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			jobs <- i
		}
	}()

	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			jobs <- i
		}
	}()

	go func() {
		wg.Wait()
		close(jobs)
	}()

	for r := range results {
		fmt.Println("resultado:", r)
	}
	fmt.Println("Workers finalizados")
}
