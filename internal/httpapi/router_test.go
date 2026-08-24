package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"task202-forceenv/internal/service"
)

func TestRouterServesHealthAndRobotCreation(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/http.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	handler := New(app).Handler()
	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", health.Code, http.StatusOK)
	}

	payload := map[string]any{
		"name":             "http-arm",
		"dof":              1,
		"joint_limits":     []map[string]float64{{"min": -1, "max": 1}},
		"max_joint_speed":  1.5,
		"max_force_z":      60,
		"estop_window_sec": 0.5,
		"link_lengths":     []float64{0.5},
		"tool_offset":      map[string]float64{"x": 0.1},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	created := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/robots", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(created, request)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d: %s", created.Code, http.StatusCreated, created.Body.String())
	}
	var response struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.ID == "" {
		t.Fatal("create response did not contain a robot id")
	}
}
