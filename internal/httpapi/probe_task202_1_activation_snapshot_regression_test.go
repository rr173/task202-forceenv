package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"task202-forceenv/internal/httpapi"
	"task202-forceenv/internal/model"
	"task202-forceenv/internal/service"
)

func TestActivationVersionRemainsConsistentAcrossSnapshots(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/activation.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	robot, err := app.Robots.Create("snapshot-arm", 1, []model.JointLimit{{Min: -1, Max: 1}}, 1, 10, 0.5, []float64{0.5}, model.Vec3{X: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Robots.Activate(robot.ID); err != nil {
		t.Fatal(err)
	}
	stored, err := app.Robots.Get(robot.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Version != 2 || stored.Status != model.RobotActive {
		t.Fatalf("stored activation snapshot = version %d status %s, want version 2 active", stored.Version, stored.Status)
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/robots/"+robot.ID+"/limits", nil)
	httpapi.New(app).Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("limits status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var limits struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &limits); err != nil {
		t.Fatal(err)
	}
	if limits.Version != 2 {
		t.Fatalf("limits snapshot version = %d, want 2", limits.Version)
	}
}
