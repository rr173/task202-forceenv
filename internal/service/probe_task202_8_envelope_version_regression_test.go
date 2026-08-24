package service_test

import (
	"testing"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/service"
)

func TestEnvelopeVersionsRemainStableAcrossPersistence(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/version.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	robot, err := app.Robots.Create("version-arm", 1, []model.JointLimit{{Min: -2, Max: 2}}, 10, 20, 0.5, []float64{1}, model.Vec3{X: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	first, err := app.Envelopes.Create(robot.ID, "v1", "")
	if err != nil {
		t.Fatal(err)
	}
	if first.Version != 1 {
		t.Fatalf("first draft version = %d, want 1", first.Version)
	}
	if _, err := app.Envelopes.AddBody(first.ID, "body-1", model.ShapeSphere, &model.Sphere{Center: model.Vec3{X: 1}, Radius: 0.2}, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Envelopes.Publish(first.ID); err != nil {
		t.Fatal(err)
	}
	second, err := app.Envelopes.Create(robot.ID, "v2", "")
	if err != nil {
		t.Fatal(err)
	}
	if second.Version != 2 {
		t.Fatalf("second draft version = %d, want 2", second.Version)
	}
}
