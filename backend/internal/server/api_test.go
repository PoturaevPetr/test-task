package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"hr-app/internal/config"
	"hr-app/internal/server"
	"hr-app/internal/testutil"

	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func newTestRouter(t *testing.T, db *testutil.TestDB) http.Handler {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return server.NewRouter(db.Pool, logger, config.CORSConfig{
		AllowedOrigins: "*",
		AllowedMethods: "GET, POST, PUT, DELETE, OPTIONS",
		AllowedHeaders: "Content-Type, Authorization",
	})
}

func doRequest(t *testing.T, router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		payload = bytes.NewReader(data)
	}

	req := httptest.NewRequest(method, path, payload)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeJSON[T any](t *testing.T, body []byte) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	return result
}

func TestHealth(t *testing.T) {
	db := testutil.SetupDB(t)
	db.Reset(t)
	router := newTestRouter(t, db)

	rec := doRequest(t, router, http.MethodGet, "/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestDepartmentsCRUD(t *testing.T) {
	db := testutil.SetupDB(t)
	db.Reset(t)
	router := newTestRouter(t, db)

	rec := doRequest(t, router, http.MethodPost, "/api/departments", map[string]string{
		"name": "Отдел продаж",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create department: expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	created := decodeJSON[map[string]any](t, rec.Body.Bytes())
	depID, ok := created["id"].(float64)
	if !ok || depID <= 0 {
		t.Fatalf("expected department id, got %#v", created["id"])
	}

	rec = doRequest(t, router, http.MethodGet, "/api/departments", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list departments: expected 200, got %d", rec.Code)
	}

	list := decodeJSON[[]map[string]any](t, rec.Body.Bytes())
	if len(list) != 1 {
		t.Fatalf("expected 1 department, got %d", len(list))
	}

	rec = doRequest(t, router, http.MethodPut, "/api/departments/1", map[string]string{
		"name": "Отдел маркетинга",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update department: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	updated := decodeJSON[map[string]any](t, rec.Body.Bytes())
	if updated["name"] != "Отдел маркетинга" {
		t.Fatalf("expected updated name, got %#v", updated["name"])
	}

	rec = doRequest(t, router, http.MethodDelete, "/api/departments/1", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete department: expected 204, got %d", rec.Code)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/departments/1", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get deleted department: expected 404, got %d", rec.Code)
	}
}

func TestEmployeesCRUD(t *testing.T) {
	db := testutil.SetupDB(t)
	db.Reset(t)
	router := newTestRouter(t, db)

	doRequest(t, router, http.MethodPost, "/api/departments", map[string]string{"name": "Отдел продаж"})
	doRequest(t, router, http.MethodPost, "/api/departments", map[string]string{"name": "HR отдел"})

	rec := doRequest(t, router, http.MethodPost, "/api/employees", map[string]any{
		"name":            "Иванов Иван Иванович",
		"position":        "Менеджер",
		"department_ids":  []int{1, 2},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create employee: expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	created := decodeJSON[map[string]any](t, rec.Body.Bytes())
	if created["name"] != "Иванов Иван Иванович" {
		t.Fatalf("unexpected name: %#v", created["name"])
	}

	departments, ok := created["departments"].([]any)
	if !ok || len(departments) != 2 {
		t.Fatalf("expected 2 departments, got %#v", created["departments"])
	}

	rec = doRequest(t, router, http.MethodGet, "/api/employees/1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get employee: expected 200, got %d", rec.Code)
	}

	rec = doRequest(t, router, http.MethodPut, "/api/employees/1", map[string]any{
		"name":           "Иванов Иван Петрович",
		"position":       "Старший менеджер",
		"department_ids": []int{1},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update employee: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	updated := decodeJSON[map[string]any](t, rec.Body.Bytes())
	if updated["position"] != "Старший менеджер" {
		t.Fatalf("unexpected position: %#v", updated["position"])
	}

	rec = doRequest(t, router, http.MethodDelete, "/api/employees/1", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete employee: expected 204, got %d", rec.Code)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/employees/1", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get deleted employee: expected 404, got %d", rec.Code)
	}
}

func TestEmployeeValidation(t *testing.T) {
	db := testutil.SetupDB(t)
	db.Reset(t)
	router := newTestRouter(t, db)

	rec := doRequest(t, router, http.MethodPost, "/api/employees", map[string]any{
		"name":           "A",
		"position":       "Менеджер",
		"department_ids": []int{1},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for short name, got %d", rec.Code)
	}

	rec = doRequest(t, router, http.MethodPost, "/api/employees", map[string]any{
		"name":           "Иванов Иван",
		"position":       "Менеджер",
		"department_ids": []int{999},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid department, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDepartmentWithEmployees(t *testing.T) {
	db := testutil.SetupDB(t)
	db.Reset(t)
	router := newTestRouter(t, db)

	doRequest(t, router, http.MethodPost, "/api/departments", map[string]string{"name": "Отдел разработки"})
	doRequest(t, router, http.MethodPost, "/api/employees", map[string]any{
		"name":           "Петрова Анна",
		"position":       "Разработчик",
		"department_ids": []int{1},
	})

	rec := doRequest(t, router, http.MethodGet, "/api/departments/1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get department: expected 200, got %d", rec.Code)
	}

	dep := decodeJSON[map[string]any](t, rec.Body.Bytes())
	employees := dep["employees"].([]any)
	if len(employees) != 1 {
		t.Fatalf("expected 1 employee in department, got %d", len(employees))
	}
}
