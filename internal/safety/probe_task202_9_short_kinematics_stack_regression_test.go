package safety_test

import (
	"testing"

	"task202-forceenv/internal/geometry"
	"task202-forceenv/internal/model"
	"task202-forceenv/internal/safety"
)

func TestShortJointVectorIsRejectedWithoutPanic(t *testing.T) {
	kin := geometry.NewKinematics([]float64{1, 1}, model.Vec3{Z: 0.1})
	detector := safety.NewCollisionDetector(kin, 0.03, nil)
	if hit, _, _ := detector.Check([]float64{0}); hit {
		t.Fatal("short joint vector unexpectedly reported a collision")
	}
	if _, err := model.NewRobotConfig("invalid", 2, []model.JointLimit{{Min: -1, Max: 1}, {Min: -1, Max: 1}}, 1, 1, 1, []float64{1}, model.Vec3{X: 0.1}); err == nil {
		t.Fatal("short link configuration was accepted")
	}
}
