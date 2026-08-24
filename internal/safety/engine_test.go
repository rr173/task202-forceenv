package safety

import (
	"math"
	"testing"

	"task202-forceenv/internal/geometry"
	"task202-forceenv/internal/model"
	"task202-forceenv/internal/trajectory"
)

func testRobot() *model.RobotConfig {
	return &model.RobotConfig{
		DOF:             2,
		JointLimits:     []model.JointLimit{{Min: -2.967, Max: 2.967}, {Min: -2.967, Max: 2.967}},
		MaxJointSpeed:   1.5,
		MaxForceZ:       60,
		EstopWindowSec:  0.5,
		LinkLengths:     []float64{0.5, 0.4},
		ToolOffset:      model.Vec3{X: 0.05, Z: 0.1},
		Status:          model.RobotActive,
		Version:         1,
	}
}

func TestEngineJointLimit(t *testing.T) {
	robot := testRobot()
	// 5 秒内从 0 缓慢到 3.5 rad：速度 0.7 < 1.5 不触发速度违规；
	// 角度在 t≈4.24 处超过 2.967 限位 → 触发限位违规
	pts := []model.TrajectoryPoint{
		{T: 0, Joints: []float64{0, 0}},
		{T: 5, Joints: []float64{3.5, 0}},
	}
	segs := []model.TrajectorySegment{{Status: model.SegmentInterpolated, TStart: 0, TEnd: 5, PointCount: 2}}
	chk := NewChecker(robot)
	eng := NewEngine(chk, nil, 0.5)
	result, vs := eng.Run(pts, nil, segs)
	if result != model.ResultViolated {
		t.Fatalf("expected violated, got %s", result)
	}
	if vs[0].Type != model.ViolationJointLimit {
		t.Fatalf("expected joint_limit violation, got %s", vs[0].Type)
	}
}

func TestEngineEstopWindow(t *testing.T) {
	robot := testRobot()
	// Fz 持续超阈值：采样 0.5s 间隔，t=1.0 时窗口 [0.5,1.0] 内超限跨度 0.5s >= 窗口
	pts := []model.TrajectoryPoint{
		{T: 0, Joints: []float64{0, 0}},
		{T: 2, Joints: []float64{0.1, -0.1}},
	}
	smp := []model.ForceSample{
		{T: 0, FZ: 80},
		{T: 0.5, FZ: 80},
		{T: 1.0, FZ: 80},
		{T: 1.5, FZ: 80},
	}
	segs := []model.TrajectorySegment{{Status: model.SegmentInterpolated, TStart: 0, TEnd: 2, PointCount: 2}}
	chk := NewChecker(robot)
	eng := NewEngine(chk, nil, 0.1)
	result, vs := eng.Run(pts, smp, segs)
	if result != model.ResultViolated {
		t.Fatalf("expected violated, got %s", result)
	}
	found := false
	for _, v := range vs {
		if v.Type == model.ViolationEstopWindow {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected estop_window violation, got %+v", vs)
	}
}

func TestEngineCollision(t *testing.T) {
	robot := testRobot()
	kin := geometry.NewKinematics(robot.LinkLengths, robot.ToolOffset)
	// 禁入球位于轨迹 t=12s 尖端位置 (0.583,0.724,0.1) 附近
	body := model.EnvelopeBody{
		Name:  "cell",
		Shape: model.ShapeSphere,
		Sphere: &model.Sphere{Center: model.Vec3{X: 0.54, Y: 0.75, Z: 0.1}, Radius: 0.05},
	}
	col := NewCollisionDetector(kin, kin.ToolRadius(), []model.EnvelopeBody{body})
	var pts []model.TrajectoryPoint
	for t := 0.0; t <= 14; t += 0.5 {
		pts = append(pts, model.TrajectoryPoint{T: t, Joints: []float64{0.3 + 0.05*t, -0.4 + 0.04*t}})
	}
	segs := []model.TrajectorySegment{{Status: model.SegmentInterpolated, TStart: 0, TEnd: 14, PointCount: len(pts)}}
	chk := NewChecker(robot)
	eng := NewEngine(chk, col, 0.5)
	result, vs := eng.Run(pts, nil, segs)
	if result != model.ResultViolated {
		t.Fatalf("expected violated, got %s", result)
	}
	fv := FirstViolation(vs)
	if fv.Type != model.ViolationCollision {
		t.Fatalf("expected collision, got %s", fv.Type)
	}
	if math.Abs(fv.T-12.0) > 0.51 {
		t.Fatalf("first collision at t=%.3f, want ~12", fv.T)
	}
}

func TestEngineGapInconclusive(t *testing.T) {
	robot := testRobot()
	pts := []model.TrajectoryPoint{{T: 0, Joints: []float64{0, 0}}}
	segs := []model.TrajectorySegment{{Status: model.SegmentInvalid, TStart: 0, TEnd: 0, PointCount: 1, GapRatio: 1}}
	chk := NewChecker(robot)
	eng := NewEngine(chk, nil, 0.1)
	result, _ := eng.Run(pts, nil, segs)
	if result != model.ResultInconclusive {
		t.Fatalf("expected inconclusive, got %s", result)
	}
}

var _ = trajectory.Digest
