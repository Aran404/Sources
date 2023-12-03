package main

import (
	"fmt"
	"time"

	runner "github.com/go-task-pool/internal/handlers"
)

func main() {
	runner := runner.New(50)

	for i := 0; i <= 51; i++ {
		runner.CreateTask()

		go func(i int) {
			defer runner.Done()

			// Do stuff
			fmt.Printf("Doing work: %v\n", i)

			// Should stop at 50, wait for 5 seconds then do 51.
			time.Sleep(time.Second * 5)
		}(i)
	}

	runner.Wait()
}
