package model

import (
	"fmt"
	"strings"
	"time"
)

// RobotStatus 描述机器人配置的生命周期状态。
// 草稿机器人可以自由修改；激活后其几何与动力学参数被验证流程锁定，
// 必须停用后才能再次编辑，保证已产生的验证结论可溯源。
type RobotStatus string

const (
	RobotDraft   RobotStatus = "draft"
	RobotActive  RobotStatus = "active"
	RobotRetired RobotStatus = "retired"
)

// JointLimit 单个关节的角度限位（弧度）。
type JointLimit struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// Validate 校验限位区间合法性：min 必须严格小于 max。
func (l JointLimit) Validate() error {
	if l.Max <= l.Min {
		return fmt.Errorf("%w: joint limit max (%v) must be > min (%v)", ErrInvalidArgument, l.Max, l.Min)
	}
	return nil
}

// Contains 判断角度是否落在闭区间内。
func (l JointLimit) Contains(v float64) bool {
	return v >= l.Min && v <= l.Max
}

// RobotConfig 一台工业机器人的安全配置。
// 关节数（DOF）在创建后不可变更，限位、速度、力阈值与急停窗口
// 共同构成验证引擎使用的动力学判定参数。
type RobotConfig struct {
	ID              string       `json:"id"`
	Name            string       `json:"name"`
	DOF             int          `json:"dof"`
	JointLimits     []JointLimit `json:"joint_limits"`
	MaxJointSpeed   float64      `json:"max_joint_speed_rad_s"` // rad/s
	MaxForceZ       float64      `json:"max_force_z_n"`         // N
	EstopWindowSec  float64      `json:"estop_window_sec"`      // 力超限持续窗口（秒）
	LinkLengths     []float64    `json:"link_lengths"`          // 平面多连杆长度（米）
	ToolOffset      Vec3         `json:"tool_offset"`           // 工具尖端相对末端偏移（米）
	Status          RobotStatus  `json:"status"`
	Version         int          `json:"version"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

// NewRobotConfig 构造一个草稿机器人并做一次性校验。
func NewRobotConfig(name string, dof int, limits []JointLimit, maxSpeed, maxForce, estop float64, links []float64, tool Vec3) (*RobotConfig, error) {
	r := &RobotConfig{
		Name:           name,
		DOF:            dof,
		JointLimits:    limits,
		MaxJointSpeed:  maxSpeed,
		MaxForceZ:      maxForce,
		EstopWindowSec: estop,
		LinkLengths:    links,
		ToolOffset:     tool,
		Status:         RobotDraft,
		Version:        1,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return r, nil
}

// Validate 校验几何与动力学参数一致性：
// 限位数量、连杆数量都必须与 DOF 相等，所有限位合法，速度/力/窗口为正。
func (r *RobotConfig) Validate() error {
	if r.DOF < 1 || r.DOF > 16 {
		return fmt.Errorf("%w: dof must be in [1,16], got %d", ErrInvalidArgument, r.DOF)
	}
	if len(r.JointLimits) != r.DOF {
		return fmt.Errorf("%w: joint_limits count %d != dof %d", ErrInvalidArgument, len(r.JointLimits), r.DOF)
	}
	for i, l := range r.JointLimits {
		if err := l.Validate(); err != nil {
			return fmt.Errorf("joint %d: %w", i, err)
		}
	}
	if len(r.LinkLengths) != r.DOF {
		return fmt.Errorf("%w: link_lengths count %d != dof %d", ErrInvalidArgument, len(r.LinkLengths), r.DOF)
	}
	for i, ln := range r.LinkLengths {
		if ln <= 0 {
			return fmt.Errorf("%w: link %d length must be positive", ErrInvalidArgument, i)
		}
	}
	if r.MaxJointSpeed <= 0 || r.MaxForceZ <= 0 || r.EstopWindowSec <= 0 {
		return fmt.Errorf("%w: max_joint_speed/max_force_z/estop_window_sec must be positive", ErrInvalidArgument)
	}
	if r.ToolOffset.X == 0 && r.ToolOffset.Y == 0 && r.ToolOffset.Z == 0 {
		return fmt.Errorf("%w: tool_offset must not be zero vector", ErrInvalidArgument)
	}
	return nil
}

// DisplayName 返回形如 "forceenv-r6" 的可读标识。
func (r *RobotConfig) DisplayName() string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(r.Name), " ", "-"))
}
