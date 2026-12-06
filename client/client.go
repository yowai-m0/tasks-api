package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// type ChangesField struct {
// 	Title string `json:"title"`
// 	Done  bool   `json:"done"`
// }

type TitleTaks struct {
	Title string `json:"title"`
}

func clientGet(url string) ([]Task, error) {
	client := http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("error request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error do request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("error read request body: %w", err)
		}
		return nil, fmt.Errorf("status code return: %d - %s", resp.StatusCode, body)
	}

	var taskSlice []Task

	if err := json.NewDecoder(resp.Body).Decode(&taskSlice); err != nil {
		return nil, fmt.Errorf("errors decode json data: %w", err)
	}

	return taskSlice, nil
}

func clientPost(url, title string) (Task, error) {
	client := http.Client{Timeout: 5 * time.Second}
	info := TitleTaks{
		Title: title,
	}
	data, err := json.Marshal(info)
	if err != nil {
		return Task{}, fmt.Errorf("errors marshal data: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return Task{}, fmt.Errorf("error create request post: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return Task{}, fmt.Errorf("error do reques: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return Task{}, fmt.Errorf("errors read response body: %w", err)
		}
		return Task{}, fmt.Errorf("return code: %d - %s", resp.StatusCode, body)
	}

	var task Task
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		return Task{}, fmt.Errorf("errors decode response body: %w", err)
	}

	return task, nil
}

func clientPatch(reader *bufio.Reader, url string) error {
	client := http.Client{Timeout: 5 * time.Second}
	fmt.Println("Choose task")
	inputId, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("errors read id: %w", err)
	}
	clearId := strings.TrimSpace(inputId)
	id, err := strconv.Atoi(clearId)
	urlz := fmt.Sprintf("%s/%d", url, id)
	if err != nil {
		return fmt.Errorf("errors - id should be num: %w", err)
	}

	fmt.Println("Choose action")
	fmt.Println("1. Change the title")
	fmt.Println("2. Note the completion")

	numInput, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("errors read choose: %w", err)
	}
	clearInput := strings.TrimSpace(numInput)
	choose, err := strconv.Atoi(clearInput)
	if err != nil {
		return fmt.Errorf("errors: chooes should be num: %w", err)
	}

	switch choose {
	case 1:
		fmt.Println("Введите новое название:")
		newTitle, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("errors read title: %w", err)
		}
		clearTitle := strings.TrimSpace(newTitle)
		if clearTitle == "" {
			return errors.New("errors: new title is empty")
		}
		info := TitleTaks{
			Title: clearTitle,
		}

		bodyTitle, err := json.Marshal(info)
		if err != nil {
			return fmt.Errorf("errors marshal json: %w", err)
		}
		req, err := http.NewRequest(http.MethodPatch, urlz, bytes.NewReader(bodyTitle))
		if err != nil {
			return fmt.Errorf("errors create new request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("errors do request: %w", err)
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return fmt.Errorf("errors read response body: %w", err)
			}
			return fmt.Errorf("return code %d - %s", resp.StatusCode, body)
		}

		var updateTitle Task

		if err := json.NewDecoder(resp.Body).Decode(&updateTitle); err != nil {
			return fmt.Errorf("errors decode: %w", err)
		}
		fmt.Println("Successfully changed")

	case 2:
		fmt.Println("Какое значение поставить:")
		fmt.Println("1. True\n2. False")
		chooseStatus, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("errors read choose: %w", err)
		}
		clearChoose := strings.TrimSpace(chooseStatus)
		status, err := strconv.Atoi(clearChoose)
		if err != nil {
			return fmt.Errorf("errors: choose should be num: %w", err)
		}

		var bodyDone string
		switch status {
		case 1:
			bodyDone = `{"done":true}`
		case 2:
			bodyDone = `{"done":false}`
		default:
			return errors.New("unknown choice")
		}

		req, err := http.NewRequest(http.MethodPatch, urlz, strings.NewReader(bodyDone))
		if err != nil {
			return fmt.Errorf("errors created new request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		// fmt.Printf("METHOD: %q\n", req.Method)
		// fmt.Printf("URL:    %s\n", req.URL.String())
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("errors do url: %w", err)
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return fmt.Errorf("errors read resp body: %w", err)
			}
			return fmt.Errorf("code returns: %d - %s", resp.StatusCode, body)
		}

		var updateDone Task
		if err := json.NewDecoder(resp.Body).Decode(&updateDone); err != nil {
			return fmt.Errorf("errors decode json: %w", err)
		}
		fmt.Println("Successfully changed")
	}
	return nil
}

func clientDelete(reader *bufio.Reader, url string) error {
	client := http.Client{Timeout: 5 * time.Second}
	fmt.Println("Select a task to delete(1, 2..):")
	ruwId, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("errors read id: %w", err)
	}
	cleandId := strings.TrimSpace(ruwId)
	id, err := strconv.Atoi(cleandId)
	if err != nil {
		return fmt.Errorf("errors - id should be num: %w", err)
	}
	urlz := fmt.Sprintf("%s/%d", url, id)

	req, err := http.NewRequest(http.MethodDelete, urlz, nil)
	if err != nil {
		return fmt.Errorf("errors create new request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("errors do url: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("errors: tasks with id not found: %d", id)
	}

	if resp.StatusCode != http.StatusNoContent {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("errors read resp. body: %w", err)
		}
		return fmt.Errorf("return code: %d - %s", resp.StatusCode, body)
	}

	fmt.Println("Tasks successfully delete")
	return nil
}

func printTask(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("Задач нет! Список пуст!")
		return
	}

	for _, task := range tasks {
		if task.Done {
			fmt.Printf("[x] %d. - %s:\n\tTime created: %v\n", task.ID, task.Title, task.CreatedAt.Truncate(time.Second))
		} else {
			fmt.Printf("[ ] %d. - %s:\n\tTime created: %v\n", task.ID, task.Title, task.CreatedAt.Truncate(time.Second))
		}
	}
}

func Menu() {
	fmt.Println("--MENU--")
	fmt.Println("1. Create task") // Post
	fmt.Println("2. Get task")    // Get
	fmt.Println("3. Change part") // Patch
	fmt.Println("4. Delete task") // Delete
	fmt.Println("0. Exit")
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	url := "http://localhost:8080/tasks"
	for {
		Menu()
		fmt.Println("Choose Action (1, 2..)")
		rawInput, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("main: errors read input - %v", err)
			return
		}

		clearInput := strings.TrimSpace(rawInput)
		choose, err := strconv.Atoi(clearInput)
		if err != nil {
			fmt.Println("Errors: choose should be number", err)
			continue
		}

		switch choose {
		case 1:
			fmt.Println("Введите название задачи: ")
			inputTitle, _ := reader.ReadString('\n')
			clearInputTitle := strings.TrimSpace(inputTitle)

			data2, err := clientPost(url, clearInputTitle)
			if err != nil {
				log.Println("errors client post:", err)
				continue
			}

			fmt.Printf("Задача создана %d: %s\n", data2.ID, data2.Title)

		case 2:
			data, err := clientGet(url)
			if err != nil {
				log.Printf("Main: error get url - %v", err)
				continue
			}
			printTask(data)

		case 3:
			err := clientPatch(reader, url)
			if err != nil {
				log.Printf("errors: %v", err)
				continue
			}

		case 4:
			err := clientDelete(reader, url)
			if err != nil {
				log.Printf("main errors: %v", err)
				continue
			}

		case 0:
			fmt.Println("Закрыто")
			return
		default:
			fmt.Println("Неизвестная команда!")
			continue
		}
	}
}
