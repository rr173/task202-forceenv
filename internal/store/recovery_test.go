package store

import (
	"testing"

	"task202-forceenv/internal/model"
)

func TestRobotStorePersistsAcrossReopen(t *testing.T) {
	dsn := t.TempDir() + "/recovery.db"

	db, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	robots := NewRobotStore(db)
	want := &model.RobotConfig{
		ID:             "robot-recovery",
		Name:           "recovery-arm",
		DOF:            1,
		JointLimits:    []model.JointLimit{{Min: -1, Max: 1}},
		MaxJointSpeed:  1.5,
		MaxForceZ:      60,
		EstopWindowSec: 0.5,
		LinkLengths:    []float64{0.5},
		ToolOffset:     model.Vec3{X: 0.1},
		Status:         model.RobotActive,
		Version:        2,
	}
	if err := robots.Create(want); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	got, err := NewRobotStore(db).Get(want.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != want.Name || got.Status != want.Status || got.Version != want.Version {
		t.Fatalf("reopened robot mismatch: got %+v want %+v", got, want)
	}
	if len(got.JointLimits) != 1 || got.JointLimits[0] != want.JointLimits[0] {
		t.Fatalf("reopened joint limits mismatch: got %+v want %+v", got.JointLimits, want.JointLimits)
	}
}
