package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"tasks-api/internal/models"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseUrl string) *Client {
	return &Client{
		baseURL: baseUrl,
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *Client) parseErrors(resp *http.Response) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("status %d (failed to read body %s)", resp.StatusCode, err)
	}
	return fmt.Errorf("status %d, body %s", resp.StatusCode, string(body))
}

func (c *Client) GetTasks() ([]models.Task, error) {
	resp, err := c.http.Get(c.baseURL + "/tasks")
	if err != nil {
		return nil, fmt.Errorf("errors get tasks: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseErrors(resp)
	}

	var tasks []models.Task
	if err := json.NewDecoder(resp.Body).Decode(&tasks); err != nil {
		return nil, fmt.Errorf("errors decode json: %w", err)
	}
	return tasks, nil
}

func (c *Client) CreateTask(title string) (models.Task, error) {
	body, _ := json.Marshal(map[string]string{"title": title})
	resp, err := c.http.Post(c.baseURL+"/tasks", "application/json", bytes.NewReader(body))
	if err != nil {
		return models.Task{}, fmt.Errorf("errors post task: %w", err)
	}

	if resp.StatusCode != http.StatusCreated {
		return models.Task{}, c.parseErrors(resp)
	}

	var tasks models.Task
	if err := json.NewDecoder(resp.Body).Decode(&tasks); err != nil {
		return models.Task{}, fmt.Errorf("errors decoding json: %w", err)
	}

	return tasks, nil
}

func (c *Client) PatchTask(id int, title *string, done *bool) (models.Task, error) {
	payload := make(map[string]interface{})
	if title != nil {
		payload["title"] = *title
	}
	if done != nil {
		payload["done"] = *done
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return models.Task{}, fmt.Errorf("errors marhal json: %w", err)
	}

	// url := fmt.Sprintf("%s/tasks/%d", c.baseURL, id)

	// // ВРЕМЕННАЯ ОТЛАДКА
	// fmt.Printf("[DEBUG] PATCH %s\n", url)
	// fmt.Printf("[DEBUG] Body: %s\n", string(body))

	req, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("%s/tasks/%d", c.baseURL, id), bytes.NewReader(body))
	if err != nil {
		return models.Task{}, fmt.Errorf("errors new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return models.Task{}, fmt.Errorf("errors do req: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return models.Task{}, c.parseErrors(resp)
	}

	var task models.Task
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		return models.Task{}, fmt.Errorf("errors json decoding: %w", err)
	}

	return task, nil
}

func (c *Client) DeleteTask(id int) error {
	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/tasks/%d", c.baseURL, id), nil)
	if err != nil {
		return fmt.Errorf("errors new req: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("errors do req: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return c.parseErrors(resp)
	}

	return nil
}
