package safety_test

import (
	"strings"
	"testing"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/safety"
	"task202-forceenv/internal/service"
	"task202-forceenv/internal/store"
)

func TestJointIndexRemainsZeroBasedAcrossEvidence(t *testing.T) {
	cfg, err := model.NewRobotConfig("index-arm", 1, []model.JointLimit{{Min: -1, Max: 1}}, 10, 20, 0.5, []float64{1}, model.Vec3{X: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	engine := safety.NewEngine(safety.NewChecker(cfg), nil, 0.5)
	result, violations := engine.Run([]model.TrajectoryPoint{{T: 0, Joints: []float64{2}}, {T: 1, Joints: []float64{2}}}, []model.ForceSample{{T: 0, FZ: 0, Unit: "N"}, {T: 1, FZ: 0, Unit: "N"}}, []model.TrajectorySegment{{Index: 0, Status: model.SegmentInterpolated, TStart: 0, TEnd: 1, PointCount: 2}})
	if result != model.ResultViolated || len(violations) == 0 {
		t.Fatalf("engine result = %s, violations = %v", result, violations)
	}
	if violations[0].JointIndex != 0 {
		t.Fatalf("engine joint index = %d, want 0", violations[0].JointIndex)
	}
	app, err := service.NewApp(t.TempDir() + "/index.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	vs := store.NewValidationStore(app.DB)
	if err := vs.AddViolations(7, violations[:1]); err != nil {
		t.Fatal(err)
	}
	stored, err := vs.Violations(7)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) != 1 || stored[0].JointIndex != 0 {
		t.Fatalf("stored joint index = %v, want zero-based 0", stored)
	}
	if text := safety.Describe(stored[0]); !strings.Contains(text, "joint=0") {
		t.Fatalf("description = %q, want joint=0", text)
	}
}
