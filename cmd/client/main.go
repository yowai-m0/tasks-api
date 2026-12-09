package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"tasks-api/internal/api"
	"tasks-api/internal/models"
)

var reader = bufio.NewReader(os.Stdin)

func readString(text string) (string, error) {
	fmt.Print(text)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("errors read string")
	}

	return strings.TrimSpace(input), nil
}

func readInt(text string) (int, error) {
	input, err := readString(text)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(input)
}

func printTask(tasks []models.Task) {
	if len(tasks) == 0 {
		fmt.Println("Задач нет!")
		return
	}

	for _, t := range tasks {
		status := "[ ]"
		if t.Done {
			status = "[x]"
		}
		fmt.Printf("%s %d. %s (создано: %v)\n", status, t.ID, t.Title, t.Created_at.Format("2006-01-02 15:04"))
	}
}

func main() {
	client := api.NewClient("http://localhost:8080")

	for {
		fmt.Println("\n--MENU--")
		fmt.Println("1. Create task")
		fmt.Println("2. Get tasks")
		fmt.Println("3. Change task")
		fmt.Println("4. Delete task")
		fmt.Println("0. Exit")

		choice, err := readInt("Choose action: ")
		if err != nil {
			fmt.Println("Ошибка: нужно ввести число")
			continue
		}

		switch choice {
		case 1:
			title, err := readString("Введите название задачи: ")
			if err != nil {
				log.Println("Ошибка ввода:", err)
				continue
			}

			task, err := client.CreateTask(title)
			if err != nil {
				log.Println("Ошибка создания:", err)
				continue
			}
			fmt.Printf("Создана задача %d: %s\n", task.ID, task.Title)

		case 2:
			tasks, err := client.GetTasks()
			if err != nil {
				log.Println("Ошибка получения задач:", err)
				continue
			}
			printTask(tasks)

		case 3:
			id, err := readInt("Введите ID задачи: ")
			if err != nil {
				fmt.Println("Ошибка: ID должно быть числом")
				continue
			}

			fmt.Println("Что изменить? 1. Title  2. Done")
			action, err := readInt("Выбор: ")
			if err != nil {
				fmt.Println("Ошибка: нужно ввести число")
				continue
			}

			if action == 1 {
				newTitle, err := readString("Новое название: ")
				if err != nil {
					log.Println("Ошибка ввода:", err)
					continue
				}
				_, err = client.PatchTask(id, &newTitle, nil)
				if err != nil {
					log.Println("Ошибка обновления:", err)
				} else {
					fmt.Println("Успешно обновлено!")
				}
			} else if action == 2 {
				fmt.Println("1. True  2. False")
				status, err := readInt("Выбор: ")
				if err != nil {
					fmt.Println("Ошибка: нужно ввести число")
					continue
				}
				done := status == 1
				_, err = client.PatchTask(id, nil, &done)
				if err != nil {
					log.Println("Ошибка обновления:", err)
				} else {
					fmt.Println("Успешно обновлено!")
				}
			} else {
				fmt.Println("Неизвестное действие")
			}

		case 4:
			id, err := readInt("Введите ID задачи для удаления: ")
			if err != nil {
				fmt.Println("Ошибка: ID должно быть числом")
				continue
			}
			if err := client.DeleteTask(id); err != nil {
				log.Println("Ошибка удаления:", err)
			} else {
				fmt.Println("Удалено!")
			}

		case 0:
			fmt.Println("Выход...")
			return
		}
	}
}
