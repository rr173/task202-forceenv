package model

import (
	"fmt"
	"time"
)

// TrajectoryStatus 轨迹生命周期。
// 上传中 → 待验证 →（违规 | 通过）→ 已封存。
// 已封存轨迹只读，相同内容再次上传会派生新验证版本而非改写旧记录。
type TrajectoryStatus string

const (
	TrajectoryUploading TrajectoryStatus = "uploading"
	TrajectoryPending   TrajectoryStatus = "pending"
	TrajectoryViolated  TrajectoryStatus = "violated"
	TrajectoryPassed    TrajectoryStatus = "passed"
	TrajectoryArchived  TrajectoryStatus = "archived"
)

// Trajectory 一段待验证的关节轨迹。
// Digest 是轨迹点与力采样的内容摘要，用于幂等去重与封存版本识别。
type Trajectory struct {
	ID          string           `json:"id"`
	RobotID     string           `json:"robot_id"`
	Name        string           `json:"name"`
	Digest      string           `json:"digest"`
	DOF         int              `json:"dof"`
	Status      TrajectoryStatus `json:"status"`
	PointCount  int              `json:"point_count"`
	SampleCount int              `json:"sample_count"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

// TrajectoryPoint 一个带时间戳的关节角度快照（弧度）。
type TrajectoryPoint struct {
	ID           int       `json:"id"`
	TrajectoryID string    `json:"trajectory_id"`
	Seq          int       `json:"seq"`
	T            float64   `json:"t_sec"`
	Joints       []float64 `json:"joints_rad"`
}

// Validate 校验点与轨迹 DOF 匹配、时间戳不倒退。
func (p *TrajectoryPoint) Validate(dof int) error {
	if len(p.Joints) != dof {
		return fmt.Errorf("%w: point joints %d != trajectory dof %d", ErrDofMismatch, len(p.Joints), dof)
	}
	if p.T < 0 {
		return fmt.Errorf("%w: point time must be >= 0", ErrInvalidArgument)
	}
	return nil
}

// ForceSample 一个带时间戳的力传感器采样（N）。
type ForceSample struct {
	ID           int     `json:"id"`
	TrajectoryID string  `json:"trajectory_id"`
	Seq          int     `json:"seq"`
	T            float64 `json:"t_sec"`
	FX           float64 `json:"fx_n"`
	FY           float64 `json:"fy_n"`
	FZ           float64 `json:"fz_n"`
	Unit         string  `json:"unit"`
}

// Validate 校验力采样合法性；仅支持牛顿（N）单位。
func (s *ForceSample) Validate() error {
	if s.Unit != "N" {
		return fmt.Errorf("%w: force unit %q is not accepted (only N supported)", ErrUnknownUnit, s.Unit)
	}
	if s.T < 0 {
		return fmt.Errorf("%w: sample time must be >= 0", ErrInvalidArgument)
	}
	return nil
}
