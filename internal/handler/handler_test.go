package handler

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"tasks-api/internal/models"
	"testing"
	"time"
)

type mockStorage struct {
	tasks []models.Task
	err   error
}

func (m *mockStorage) GetAll(ctx context.Context) ([]models.Task, error) {
	return m.tasks, m.err
}

func (m *mockStorage) GetByID(ctx context.Context, id int) (models.Task, error) {
	for _, t := range m.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return models.Task{}, m.err
}

func (m *mockStorage) Create(ctx context.Context, title string) (models.Task, error) {
	if m.err != nil {
		return models.Task{}, m.err
	}

	newTask := models.Task{
		ID:         1,
		Title:      title,
		Done:       false,
		Created_at: time.Now(),
	}
	return newTask, nil
}

func (m *mockStorage) Delete(ctx context.Context, id int) error {
	return m.err
}

func (m *mockStorage) Patch(ctx context.Context, id int, title *string, done *bool) (models.Task, error) {
	return models.Task{}, m.err
}

func TestBadJSON_EmptyTitle(t *testing.T) {
	mock := &mockStorage{}
	h := New(mock, slog.New(slog.NewTextHandler(io.Discard, nil)))
	body := fmt.Sprintln(`{"title":}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateTask(rec, req)

	want := http.StatusBadRequest
	t.Logf("ожидали %d, получили %d", want, rec.Code)
	if rec.Code != want {
		t.Errorf("ожидали %d, получили %d", want, rec.Code)
	}
}

func TestPostLongTitle(t *testing.T) {
	mock := &mockStorage{}
	h := New(mock, slog.New(slog.NewTextHandler(io.Discard, nil)))

	longTitle := strings.Repeat("a", 101)
	body := fmt.Sprintf(`{"title":"%s"}`, longTitle)
	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateTask(rec, req)

	want := http.StatusBadRequest
	t.Logf("ожидали %d, получили %d", want, rec.Code)
	if rec.Code != want {
		t.Errorf("ожидали %d, получили %d", want, rec.Code)
	}
}

func TestPostTitleEmpy(t *testing.T) {
	mock := &mockStorage{}
	h := New(mock, slog.New(slog.NewTextHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":""}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.CreateTask(rec, req)

	want := http.StatusBadRequest
	t.Logf("ожидали %d, получили %d", want, rec.Code)
	if rec.Code != want {
		t.Errorf("ожидали: %d, получили: %d", want, rec.Code)
	}
}

func TestGetTaskByID_BadRequest(t *testing.T) {
	mock := &mockStorage{}
	h := New(mock, slog.New(slog.NewTextHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPatch, "/tasks/abc", nil)
	req.SetPathValue("id", "abc")
	rec := httptest.NewRecorder()

	h.PatchTask(rec, req)

	want := http.StatusBadRequest
	t.Logf("ожидали: %d , получили: %d", want, rec.Code)
	if rec.Code != want {
		t.Errorf("ожидали: %d, получили: %d", want, rec.Code)
	}
}

func TestDeleteHandler(t *testing.T) {
	mock := &mockStorage{}
	h := New(mock, slog.New(slog.NewTextHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodDelete, "/tasks/abc", nil)
	req.SetPathValue("id", "abc")
	rec := httptest.NewRecorder()

	h.Delete(rec, req)

	want := http.StatusBadRequest
	t.Logf("ожидали: %d, получили: %d", want, rec.Code)
	if rec.Code != want {
		t.Errorf("ожидали: %d, получили: %d", want, rec.Code)
	}
}

func TestPatchHandler(t *testing.T) {
	mock := &mockStorage{}
	h := New(mock, slog.New(slog.NewTextHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPatch, "/tasks/abc", nil)
	req.SetPathValue("id", "abc")
	rec := httptest.NewRecorder()

	h.PatchTask(rec, req)

	want := http.StatusBadRequest
	t.Logf("ожидали: %d, получили: %d", want, rec.Code)
	if rec.Code != want {
		t.Errorf("ожидали: %d, получили: %d", want, rec.Code)
	}
}

func TestPatchBadRequest(t *testing.T) {
	mock := &mockStorage{}
	h := New(mock, slog.New(slog.NewTextHandler(io.Discard, nil)))

	tests := []struct {
		id      string
		title   string
		body    string
		wantErr int
	}{
		{id: "1", title: "broken json", body: `{"done":}`, wantErr: http.StatusBadRequest},
		{id: "1", title: "empty body", body: `{}`, wantErr: http.StatusBadRequest},
		{id: "1", title: "empty title", body: `{"title":""}`, wantErr: http.StatusBadRequest},
	}

	for _, test := range tests {
		bodys := strings.NewReader(test.body)
		req := httptest.NewRequest(http.MethodPatch, "/tasks/1", bodys)
		req.SetPathValue("id", test.id)
		rec := httptest.NewRecorder()

		h.PatchTask(rec, req)

		t.Logf("[%s] тело ответа: %s", test.title, rec.Body.String())
		if rec.Code != test.wantErr {
			t.Errorf("[%s] ожидали %d, получили %d", test.title, test.wantErr, rec.Code)
		}
	}
}

func TestPatchID(t *testing.T) {
	mock := &mockStorage{}
	h := New(mock, slog.New(slog.NewTextHandler(io.Discard, nil)))

	tests := []struct {
		id      string
		body    string
		wantErr int
	}{
		{id: "abc", body: `{"done":true}`, wantErr: http.StatusBadRequest},
		{id: "0", body: `{"done":true}`, wantErr: http.StatusBadRequest},
		{id: "-5", body: `{"done":true}`, wantErr: http.StatusBadRequest},
	}

	for _, test := range tests {
		url := fmt.Sprintf("/tasks/%s", test.id)
		bodys := strings.NewReader(test.body)
		req := httptest.NewRequest(http.MethodPatch, url, bodys)
		req.SetPathValue("id", test.id)
		rec := httptest.NewRecorder()

		h.PatchTask(rec, req)

		t.Logf("[%s] тело ответа: %s", test.id, rec.Body.String())
		if rec.Code != test.wantErr {
			t.Errorf("[%s] ожидали %d, получили %d", test.id, test.wantErr, rec.Code)
		}
	}
}

func TestGetID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		want    int
		wantErr bool
	}{
		{"положительное", "1", 1, false},
		{"не число", "abc", 0, true},
		{"пустой ID", "", 0, true},
		{"не целый ID", "1.5", 0, true},
		{"отрицательный ID", "-5", 0, true},
		{"положительный результат", "42", 42, false},
		{"нулевой результат", "0", 0, true},
	}

	for _, test := range tests {
		req := httptest.NewRequest(http.MethodGet, "/tasks/x", nil)
		req.SetPathValue("id", test.id)

		id, err := getID(req)
		gotErr := err != nil
		if gotErr != test.wantErr {
			t.Errorf("%s: ошибка: ожидали %t, получили %t", test.name, test.wantErr, gotErr)
		}

		if !test.wantErr && id != test.want {
			t.Errorf("%s: ожидали %d, получили %d", test.name, test.want, id)
		}
	}
}
