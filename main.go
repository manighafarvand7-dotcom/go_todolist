package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID    int
	Title string
	Done  bool
	When  time.Time
}

func main() {
	tasks := []Task{}
	id := 1

	daryafti := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n**** TO DO LIST ****")
		fmt.Println("1) WRITE THE TASK YOU WANNA DO")
		fmt.Println("2) SHOW YOUR TASKS")
		fmt.Println("3) DONE OR NO")
		fmt.Println("4) Exit")
		fmt.Print("Choose: ")

		choice, _ := daryafti.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {

		case "1":
			fmt.Print("Task title: ")
			title, _ := daryafti.ReadString('\n')
			title = strings.TrimSpace(title)

			task := Task{
				ID:    id,
				Title: title,
				Done:  false,
				When:  time.Now(),
			}

			tasks = append(tasks, task)
			id++
			fmt.Println("Your task added.")

		case "2":
			if len(tasks) == 0 {
				fmt.Println("You didn't add any task!")
				continue
			}

			fmt.Println("\n--- TASKS ---")
			for _, t := range tasks {
				status := " "
				if t.Done {
					status = "check"
				}
				fmt.Printf("[%s] #%d: %s (when: %s)\n",
					status, t.ID, t.Title, t.When.Format(time.RFC822))
			}

		case "3":
			if len(tasks) == 0 {
				fmt.Println("No tasks to mark done.")
				continue
			}

			fmt.Print("Enter task ID to mark done: ")
			idStr, _ := daryafti.ReadString('\n')
			idStr = strings.TrimSpace(idStr)

			taskID, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("Invalid ID (must be a number).")
				continue
			}

			found := false
			for i := range tasks {
				if tasks[i].ID == taskID {
					tasks[i].Done = true
					found = true
					fmt.Println("Task marked as done.")
					break
				}
			}
			if !found {
				fmt.Println("Task not found.")
			}

		case "4":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid choice. Please choose 1-4.")
		}
	}
}
