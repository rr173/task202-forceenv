package geometry

import (
	"math"
	"testing"

	"task202-forceenv/internal/model"
)

func TestDistanceToSphere(t *testing.T) {
	s := model.Sphere{Center: model.Vec3{X: 0, Y: 0, Z: 0}, Radius: 1}
	if d := DistanceToSphere(model.Vec3{X: 2}, s); math.Abs(d-1) > 1e-9 {
		t.Fatalf("outside distance = %v, want 1", d)
	}
	if d := DistanceToSphere(model.Vec3{}, s); math.Abs(d+1) > 1e-9 {
		t.Fatalf("inside distance = %v, want -1", d)
	}
	if d := DistanceToSphere(model.Vec3{X: 1}, s); math.Abs(d) > 1e-9 {
		t.Fatalf("surface distance = %v, want 0", d)
	}
}

func TestDistanceToCylinder(t *testing.T) {
	c := model.Cylinder{P1: model.Vec3{X: 0, Y: 0, Z: 0}, P2: model.Vec3{X: 0, Y: 0, Z: 2}, Radius: 0.5}
	// 轴心附近 → 柱内
	if d := DistanceToCylinder(model.Vec3{Z: 1}, c); d > -0.5+1e-9 {
		t.Fatalf("on-axis distance = %v, want <= -0.5", d)
	}
	// 侧向 1m → 柱外
	if d := DistanceToCylinder(model.Vec3{X: 1, Z: 1}, c); math.Abs(d-0.5) > 1e-9 {
		t.Fatalf("lateral distance = %v, want 0.5", d)
	}
}

func TestDistanceToBox(t *testing.T) {
	b := model.Box{Min: model.Vec3{X: 0, Y: 0, Z: 0}, Max: model.Vec3{X: 1, Y: 1, Z: 1}}
	if d := DistanceToBox(model.Vec3{X: 0.5, Y: 0.5, Z: 0.5}, b); d > 0 {
		t.Fatalf("inside box distance = %v, want negative", d)
	}
	if d := DistanceToBox(model.Vec3{X: 2, Y: 0.5, Z: 0.5}, b); math.Abs(d-1) > 1e-9 {
		t.Fatalf("outside box distance = %v, want 1", d)
	}
}

func TestSignedDistanceToPlane(t *testing.T) {
	pl := model.Plane{Point: model.Vec3{X: 1}, Normal: model.Vec3{X: 1}}
	if d := SignedDistanceToPlane(model.Vec3{X: 3}, pl); math.Abs(d-2) > 1e-9 {
		t.Fatalf("front distance = %v, want 2", d)
	}
	if d := SignedDistanceToPlane(model.Vec3{}, pl); math.Abs(d+1) > 1e-9 {
		t.Fatalf("behind distance = %v, want -1", d)
	}
}

func TestPointPenetratesSphere(t *testing.T) {
	body := model.EnvelopeBody{
		Name:  "cell",
		Shape: model.ShapeSphere,
		Sphere: &model.Sphere{Center: model.Vec3{X: 5}, Radius: 0.5},
	}
	pen, d := PointPenetrates(model.Vec3{X: 5.4}, body, 0.05)
	if !pen || d >= 0 {
		t.Fatalf("expected penetration near surface, pen=%v d=%v", pen, d)
	}
	pen2, _ := PointPenetrates(model.Vec3{X: 9}, body, 0.05)
	if pen2 {
		t.Fatalf("expected no penetration far away")
	}
}

func TestKinematicsForward(t *testing.T) {
	k := NewKinematics([]float64{0.5, 0.4}, model.Vec3{X: 0.05, Z: 0.1})
	tip, _ := k.Forward([]float64{0, 0})
	if math.Abs(tip.X-(0.5+0.4+0.05)) > 1e-9 || math.Abs(tip.Y) > 1e-9 || math.Abs(tip.Z-0.1) > 1e-9 {
		t.Fatalf("full extension tip = %+v", tip)
	}
	// 90° 时第一连杆垂直：x = 0.4*cos(90°) + 0.05
	tip90, _ := k.Forward([]float64{math.Pi / 2, 0})
	if math.Abs(tip90.X-(0+0.05)) > 1e-6 {
		t.Fatalf("tip at 90deg x = %v, want 0.05", tip90.X)
	}
}
