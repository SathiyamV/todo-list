package main

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"
)

type TaskDetails struct {
	id               uint
	description      string
	createdTime      time.Time
	completionStatus bool
}

var taskList []TaskDetails
var w = tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

func main() {
	var lastId uint = 1

	for i := 0; i < 5; i++ {
		task := addTask(lastId)
		lastId++
		taskList = append(taskList, task)
	}

	listTask()
	var taskId uint
	fmt.Println("Enter task ID to complete:")
	fmt.Scan(&taskId)
	completeTask(taskId)
	listTask()
	var idDelete uint
	fmt.Println("Enter task ID to delete:")
	fmt.Scan(&idDelete)
	deleteTask(idDelete)
	listTask()

}

func addTask(lastId uint) TaskDetails {

	var description string
	fmt.Print("Enter your task\n")
	fmt.Scan(&description)
	createdTime := time.Now()
	var completionStatus bool = false

	var TaskDetail = TaskDetails{
		id:               lastId,
		description:      description,
		createdTime:      createdTime,
		completionStatus: completionStatus,
	}

	return TaskDetail

}

func listTask() {

	fmt.Fprintln(w, "ID\tTask\tCreated\tDone")
	for i := 0; i < len(taskList); i++ {
		fmt.Fprintf(w,
			"%v\t%v\t%v\t%v\n",
			taskList[i].id,
			taskList[i].description,
			taskList[i].createdTime.Format("02 Jan 2006 15:04"),
			taskList[i].completionStatus,
		)
	}

	w.Flush()
}

func completeTask(taskId uint) {
	found := false

	for i := range taskList {
		if taskList[i].id == taskId {
			taskList[i].completionStatus = true
			found = true
			break
		}

	}
	if found {
		fmt.Printf("Task %v is Completed!\n", taskId)
	} else {
		fmt.Printf("Task not found\n")
	}

}

func deleteTask(idDelete uint) {
	for i := range taskList {
		if taskList[i].id == idDelete {
			taskList = append(
				taskList[:i],
				taskList[i+1:]...,
			)
			fmt.Printf("Task %v deleted \n", idDelete)
			return
		}
	}
	fmt.Println("Task not found")
}
