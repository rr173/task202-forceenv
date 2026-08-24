package model

import (
	"errors"
	"testing"
)

func TestRobotConfigValidationRejectsMismatchedGeometry(t *testing.T) {
	_, err := NewRobotConfig(
		"arm",
		2,
		[]JointLimit{{Min: -1, Max: 1}},
		1, 10, 0.5,
		[]float64{0.5, 0.4},
		Vec3{X: 0.1},
	)
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("expected invalid argument for mismatched joint limits, got %v", err)
	}
}

func TestForceSampleValidationRejectsUnsupportedUnit(t *testing.T) {
	sample := ForceSample{T: 0.2, FZ: 5, Unit: "kgf"}
	if err := sample.Validate(); !errors.Is(err, ErrUnknownUnit) {
		t.Fatalf("expected unknown unit, got %v", err)
	}
}
