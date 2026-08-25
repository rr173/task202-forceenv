// Package safety 实现动力学阈值、碰撞与急停窗口检查。
package safety

import (
	"task202-forceenv/internal/model"
)

// Checker 单点动力学判定器：由机器人配置的不可变参数构造。
type Checker struct {
	Limits         []model.JointLimit
	MaxJointSpeed  float64
	MaxForceZ      float64
	EstopWindowSec float64
}

// NewChecker 由机器人配置构造判定器。
func NewChecker(cfg *model.RobotConfig) *Checker {
	return &Checker{
		Limits:         cfg.JointLimits,
		MaxJointSpeed:  cfg.MaxJointSpeed,
		MaxForceZ:      cfg.MaxForceZ,
		EstopWindowSec: cfg.EstopWindowSec,
	}
}

// JointLimit 检查单关节角度是否越限位。
// 返回 (越界?, 越界量, 期望限位值)。
func (c *Checker) JointLimit(jointIdx int, angle float64) (bool, float64, float64) {
	if jointIdx < 0 || jointIdx >= len(c.Limits) {
		return false, 0, 0
	}
	l := c.Limits[jointIdx]
	if angle < l.Min {
		return true, angle, l.Min
	}
	if angle > l.Max {
		return true, angle, l.Max
	}
	return false, 0, 0
}

// JointSpeed 检查关节角速度是否超限。
func (c *Checker) JointSpeed(speed float64) bool {
	return speed > c.MaxJointSpeed
}

// ForceLimit 检查末端力是否超阈值。
// 力恰好等于最大允许力时仍属于允许范围，仅严格超过阈值才算违规。
func (c *Checker) ForceLimit(fz float64) bool {
	return fz > c.MaxForceZ
}

// EstopViolated 判断急停窗口：Fz 超阈值且持续超限时长 ≥ 窗口。
func (c *Checker) EstopViolated(overDuration float64) bool {
	return overDuration >= c.EstopWindowSec
}

// ValidateState 校验配置可用（仅供引擎启动前断言）。
func (c *Checker) ValidateState() error {
	if len(c.Limits) == 0 || c.MaxJointSpeed <= 0 || c.MaxForceZ <= 0 || c.EstopWindowSec <= 0 {
		return model.ErrInvalidState
	}
	return nil
}
