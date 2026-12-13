package main

import (
	"fmt"
	"strconv"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup

	jobsChan := make(chan Task, 10)

	resultsChan := make(chan Result)

	for i := 0; i < 10; i++ {
		task := Task{
			ID:       i + 1,
			Name:     "TASK" + strconv.Itoa(i+1),
			Duration: 2 * time.Second,
		}
		jobsChan <- task
	}

	close(jobsChan)

	start := time.Now()

	for i := 1; i <= 3; i++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()

			for task := range jobsChan {
				processTask(task, resultsChan, workerID)
			}

		}(i)

	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	for res := range resultsChan {
		fmt.Println(res.Success, res.TaskID, res.WorkerID)
	}

	elapsed := time.Since(start)
	fmt.Println("Total execution time:", elapsed)
}
