package service_test

import (
	"testing"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/service"
)

func TestArchivedDigestCreatesNewTrajectoryVersion(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/archive.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	robot, err := app.Robots.Create("archive-arm", 1, []model.JointLimit{{Min: -2, Max: 2}}, 10, 20, 0.5, []float64{1}, model.Vec3{X: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	first, err := app.Trajectories.Create(robot.ID, "first", "same-digest", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.DB.Exec("UPDATE trajectories SET status=? WHERE id=?", model.TrajectoryArchived, first.ID); err != nil {
		t.Fatal(err)
	}
	second, err := app.Trajectories.Create(robot.ID, "second", "same-digest", 1)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID == first.ID {
		t.Fatalf("archived digest reused trajectory %s, want a new version", first.ID)
	}
}
