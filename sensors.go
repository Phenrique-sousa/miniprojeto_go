package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func RunSensors(duration time.Duration) {
	rand.Seed(time.Now().UnixNano())
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	sensorData := make(chan string, 16)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			default:
				temp := rand.Intn(100)
				sensorData <- fmt.Sprintf("Temperatura: %d", temp)
				time.Sleep(time.Second)
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			default:
				pressao := rand.Intn(100)
				sensorData <- fmt.Sprintf("Pressão: %d", pressao)
				time.Sleep(time.Second)
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			default:
				umidade := rand.Intn(100)
				sensorData <- fmt.Sprintf("Umidade: %d", umidade)
				time.Sleep(time.Second)
			}
		}
	}()

	go func() {
		wg.Wait()
		close(sensorData)
	}()

	for d := range sensorData {
		fmt.Println("Leitura do sensor:", d)
	}
}
