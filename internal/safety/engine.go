package safety

import (
	"fmt"
	"math"
	"sort"
	"time"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/trajectory"
)

// Engine 验证引擎：在时间网格上逐点执行动力学阈值、急停窗口与碰撞检查，
// 收集违规证据并定位首个违规时刻。
type Engine struct {
	Checker   *Checker
	Collision *CollisionDetector
	Step      float64 // 判定网格步长（秒）
}

// NewEngine 构造验证引擎。
func NewEngine(chk *Checker, col *CollisionDetector, step float64) *Engine {
	return &Engine{Checker: chk, Collision: col, Step: step}
}

// Run 执行完整验证。
// points/samples 必须已排序；segments 用于缺口不可判定判断。
// 返回结论与按时间排序的违规列表；结论为 passed 时违规列表为空。
func (e *Engine) Run(points []model.TrajectoryPoint, samples []model.ForceSample, segs []model.TrajectorySegment) (model.ValidationResult, []model.Violation) {
	if e.Checker.ValidateState() != nil {
		return model.ResultInconclusive, []model.Violation{{
			Type:   model.ViolationGapInconclusive,
			Detail: "checker invalid state",
		}}
	}
	// 缺口不可判定：任何无效段直接返回 inconclusive
	for _, sg := range segs {
		if sg.Status == model.SegmentInvalid {
			return model.ResultInconclusive, []model.Violation{{
				T:      sg.TStart,
				Type:   model.ViolationGapInconclusive,
				Detail: fmt.Sprintf("segment %d invalid (gap ratio %.2f)", sg.Index, sg.GapRatio),
			}}
		}
	}

	aligner := trajectory.NewAligner(points, samples)
	grid := aligner.Grid(e.Step)
	if len(grid) < 2 {
		return model.ResultInconclusive, []model.Violation{{
			Type:   model.ViolationGapInconclusive,
			Detail: "insufficient grid points",
		}}
	}

	var violations []model.Violation
	seq := 0
	prevJoints := make([]float64, len(points[0].Joints))
	prevT := grid[0]

	for _, t := range grid {
		joints, ok := aligner.JointsAt(t)
		if !ok {
			continue
		}
		// 1) 关节限位（关节以零为索引）
		for ji := range joints {
			if over, actual, limit := e.Checker.JointLimit(ji, joints[ji]); over {
				violations = append(violations, model.Violation{
					Seq:        seq,
					T:          t,
					Type:       model.ViolationJointLimit,
					JointIndex: ji,
					Expected:   limit,
					Actual:     actual,
					Detail:     fmt.Sprintf("joint %d angle %.4f rad exceeds limit", ji, actual),
				})
				seq++
			}
		}
		// 2) 关节速度（前向差分）
		if t > prevT {
			for ji := range joints {
				v := (joints[ji] - prevJoints[ji]) / (t - prevT)
				if e.Checker.JointSpeed(math.Abs(v)) {
					violations = append(violations, model.Violation{
						Seq:        seq,
						T:          t,
						Type:       model.ViolationJointSpeed,
						JointIndex: ji,
						Expected:   e.Checker.MaxJointSpeed,
						Actual:     math.Abs(v),
						Detail:     fmt.Sprintf("joint %d speed %.3f rad/s exceeds limit", ji, math.Abs(v)),
					})
					seq++
				}
			}
		}
		// 3) 力阈值 + 急停窗口（非关节违规：joint_index 哨兵 -1）
		if fz, ok := aligner.ForceAt(t); ok {
			if e.Checker.ForceLimit(fz) {
				overDur := aligner.ForceOverLimitDuration(t, e.Checker.EstopWindowSec, e.Checker.MaxForceZ)
				if e.Checker.EstopViolated(overDur) {
					violations = append(violations, model.Violation{
						Seq:        seq,
						T:          t,
						Type:       model.ViolationEstopWindow,
						JointIndex: -1,
						Expected:   e.Checker.MaxForceZ,
						Actual:     fz,
						Detail:     fmt.Sprintf("Fz %.2f N over limit for %.2f s (window %.2f s)", fz, overDur, e.Checker.EstopWindowSec),
					})
				} else {
					violations = append(violations, model.Violation{
						Seq:        seq,
						T:          t,
						Type:       model.ViolationForceLimit,
						JointIndex: -1,
						Expected:   e.Checker.MaxForceZ,
						Actual:     fz,
						Detail:     fmt.Sprintf("Fz %.2f N exceeds threshold", fz),
					})
				}
				seq++
			}
		}
		// 4) 碰撞（非关节违规：joint_index 哨兵 -1）
		if e.Collision != nil {
			if pen, bodyName, depth := e.Collision.Check(joints); pen {
				violations = append(violations, model.Violation{
					Seq:        seq,
					T:          t,
					Type:       model.ViolationCollision,
					JointIndex: -1,
					BodyName:   bodyName,
					Actual:     depth,
					Detail:     fmt.Sprintf("tool penetrates forbidden body %q by %.4f m", bodyName, depth),
				})
				seq++
			}
		}
		prevJoints = joints
		prevT = t
	}

	sort.SliceStable(violations, func(i, j int) bool { return violations[i].T < violations[j].T })
	if len(violations) > 0 {
		return model.ResultViolated, violations
	}
	return model.ResultPassed, nil
}

// Now 供证据记录使用的时间戳。
func Now() time.Time { return time.Now().UTC() }
