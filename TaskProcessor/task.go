package main

import (
	"fmt"
	"time"
)

type Task struct {
	ID       int
	Name     string
	Duration time.Duration
}

type Result struct {
	TaskID   int
	WorkerID int
	Success  bool
	Err      error
}

func processTask(task Task, c chan<- Result, wID int) {
	fmt.Println("Processing task", task.Name)
	time.Sleep(task.Duration)

	c <- Result{
		TaskID:   task.ID,
		WorkerID: wID,
		Success:  true,
		Err:      nil,
	}
}
