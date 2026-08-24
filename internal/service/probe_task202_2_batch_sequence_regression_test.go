package service_test

import (
	"testing"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/service"
)

func TestBatchUploadPreservesStableSequence(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/batch.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	robot, err := app.Robots.Create("batch-arm", 1, []model.JointLimit{{Min: -2, Max: 2}}, 10, 20, 0.5, []float64{1}, model.Vec3{X: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	traj, err := app.Trajectories.Create(robot.ID, "batched", "batch-digest", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Trajectories.AddPoints(traj.ID, []model.TrajectoryPoint{{T: 0, Joints: []float64{0}}, {T: 1, Joints: []float64{0.1}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Trajectories.AddPoints(traj.ID, []model.TrajectoryPoint{{T: 2, Joints: []float64{0.2}}, {T: 3, Joints: []float64{0.3}}}); err != nil {
		t.Fatal(err)
	}
	rows, err := app.DB.Query("SELECT seq FROM trajectory_points WHERE trajectory_id=? ORDER BY id", traj.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []int
	for rows.Next() {
		var seq int
		if err := rows.Scan(&seq); err != nil {
			t.Fatal(err)
		}
		got = append(got, seq)
	}
	want := []int{0, 1, 2, 3}
	if len(got) != len(want) {
		t.Fatalf("stored sequence length = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("stored sequence = %v, want %v", got, want)
		}
	}
}
