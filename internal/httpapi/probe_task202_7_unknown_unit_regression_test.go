package httpapi_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"task202-forceenv/internal/httpapi"
	"task202-forceenv/internal/model"
	"task202-forceenv/internal/service"
)

func TestUnknownForceUnitUsesValidationStatus(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/unit.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	robot, err := app.Robots.Create("unit-arm", 1, []model.JointLimit{{Min: -2, Max: 2}}, 10, 20, 0.5, []float64{1}, model.Vec3{X: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	traj, err := app.Trajectories.Create(robot.ID, "unit", "unit-digest", 1)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/trajectories/"+traj.ID+"/samples", bytes.NewBufferString(`{"samples":[{"t_sec":0,"fz_n":3,"unit":"kPa"}]}`))
	rec := httptest.NewRecorder()
	httpapi.New(app).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}
}
