package service_test

import (
	"testing"

	"task202-forceenv/internal/geometry"
	"task202-forceenv/internal/model"
	"task202-forceenv/internal/safety"
	"task202-forceenv/internal/service"
)

func TestActiveEnvelopeUsesNewestPublishedSnapshot(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/envelopes.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	robot, err := app.Robots.Create("envelope-arm", 1, []model.JointLimit{{Min: -2, Max: 2}}, 10, 20, 0.5, []float64{1}, model.Vec3{X: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	first, err := app.Envelopes.Create(robot.ID, "old", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Envelopes.AddBody(first.ID, "old-body", model.ShapeSphere, &model.Sphere{Center: model.Vec3{X: 1}, Radius: 0.2}, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Envelopes.Publish(first.ID); err != nil {
		t.Fatal(err)
	}
	second, err := app.Envelopes.Create(robot.ID, "new", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Envelopes.AddBody(second.ID, "new-body", model.ShapeSphere, &model.Sphere{Center: model.Vec3{X: 1}, Radius: 0.2}, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Envelopes.Publish(second.ID); err != nil {
		t.Fatal(err)
	}
	active, err := app.Envelopes.Active(robot.ID)
	if err != nil {
		t.Fatal(err)
	}
	if active.ID != second.ID || active.Name != "new" {
		t.Fatalf("active envelope = %s/%s, want %s/new", active.ID, active.Name, second.ID)
	}
	detector := safety.NewCollisionDetector(geometry.NewKinematics(robot.LinkLengths, robot.ToolOffset), 0.03, active.Bodies)
	if hit, _, _ := detector.Check([]float64{0}); !hit {
		t.Fatal("active envelope body was not used by collision snapshot")
	}
}
