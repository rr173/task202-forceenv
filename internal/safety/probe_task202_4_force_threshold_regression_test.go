package safety_test

import (
	"testing"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/safety"
)

func TestForceExactlyAtThresholdIsNotOverLimit(t *testing.T) {
	cfg, err := model.NewRobotConfig("force-arm", 1, []model.JointLimit{{Min: -1, Max: 1}}, 10, 10, 0.5, []float64{1}, model.Vec3{X: 0.1})
	if err != nil {
		t.Fatal(err)
	}
	engine := safety.NewEngine(safety.NewChecker(cfg), nil, 0.5)
	result, violations := engine.Run([]model.TrajectoryPoint{{T: 0, Joints: []float64{0}}, {T: 1, Joints: []float64{0}}}, []model.ForceSample{{T: 0, FZ: 10, Unit: "N"}, {T: 1, FZ: 10, Unit: "N"}}, []model.TrajectorySegment{{Index: 0, Status: model.SegmentInterpolated, TStart: 0, TEnd: 1, PointCount: 2}})
	if result != model.ResultPassed || len(violations) != 0 {
		t.Fatalf("result = %s, violations = %v, want passed with no violations", result, violations)
	}
}
