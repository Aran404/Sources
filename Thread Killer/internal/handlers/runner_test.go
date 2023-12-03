package runner

import (
	"fmt"
	"testing"
	"time"
)

func TestExample(t *testing.T) {
	c := New(3)
	for i := 1; i <= 10; i++ {
		c.CreateTask()
		go func(i int) {
			defer c.Done()

			fmt.Printf("Job %d is running\n", i)
			time.Sleep(20 * time.Millisecond)
		}(i)
	}
	c.Wait()
}

// TestManuallyClose will close after 5 jobs, others should not run
func TestManuallyClose(t *testing.T) {
	executedJobs := make(chan int, 1000)

	c := New(3)
	for i := 1; i <= 1000; i++ {
		jobId := i

		c.CreateTask()
		go func() {
			executedJobs <- jobId
			fmt.Printf("Executed job id %d\n", jobId)
			time.Sleep(10 * time.Millisecond)
			c.Done()
		}()
	}
	c.Wait()
}

func TestConcurrency(t *testing.T) {
	var maxRunningJobs = 3
	testMaxRunningJobs := make(chan uint64, 100)
	c := New(uint64(maxRunningJobs))

	for i := 1; i <= 10; i++ {
		c.CreateTask()
		go func(i int) {
			fmt.Printf("Current running jobs %d\n", c.RunningCount())
			testMaxRunningJobs <- c.RunningCount()
			time.Sleep(20 * time.Millisecond)
			c.Done()
		}(i)
	}

	c.Wait()

	for i := 1; i <= 10; i++ {
		observed := <-testMaxRunningJobs

		if observed > uint64(maxRunningJobs) {
			t.Errorf("The number of concurrency jobs has exceeded %d. Real result %d.", maxRunningJobs, int(observed))
		}
	}
}
