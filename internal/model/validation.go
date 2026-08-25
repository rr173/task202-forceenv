package model

import "time"

// ValidationStatus 验证运行生命周期。
type ValidationStatus string

const (
	ValidationRunning   ValidationStatus = "running"
	ValidationCompleted ValidationStatus = "completed"
	ValidationFailed    ValidationStatus = "failed"
)

// ValidationResult 验证结论。
type ValidationResult string

const (
	ResultPassed     ValidationResult = "passed"
	ResultViolated   ValidationResult = "violated"
	ResultInconclusive ValidationResult = "inconclusive"
)

// ViolationType 违规类别。
type ViolationType string

const (
	ViolationJointLimit     ViolationType = "joint_limit"      // 关节角度越限位
	ViolationJointSpeed     ViolationType = "joint_speed"      // 关节角速度超限
	ViolationForceLimit     ViolationType = "force_limit"      // 末端力超阈值
	ViolationCollision      ViolationType = "collision"        // 工具侵入禁入体
	ViolationEstopWindow    ViolationType = "estop_window"     // 力超限持续超过急停窗口
	ViolationGapInconclusive ViolationType = "gap_inconclusive" // 采样缺口不可判定
)

// Violation 一条违规证据。
type Violation struct {
	ID            int          `json:"id"`
	RunID         int          `json:"run_id"`
	Seq           int          `json:"seq"`
	T             float64      `json:"t_sec"`
	Type          ViolationType `json:"type"`
	// JointIndex 以零为索引；-1 表示非关节违规（碰撞/力/急停）。
	JointIndex    int          `json:"joint_index,omitempty"`
	Expected      float64      `json:"expected,omitempty"`
	Actual        float64      `json:"actual,omitempty"`
	BodyName      string       `json:"body_name,omitempty"` // 碰撞命中的禁入体名称
	Detail        string       `json:"detail"`
}

// ValidationRun 一次轨迹验证的执行记录与结论。
// 同一轨迹同一时刻只允许一个 running 状态的任务。
type ValidationRun struct {
	ID              int              `json:"id"`
	TrajectoryID    string           `json:"trajectory_id"`
	EnvelopeID      string           `json:"envelope_id"`
	EnvelopeVersion int              `json:"envelope_version"`
	RobotVersion    int              `json:"robot_version"`
	Status          ValidationStatus `json:"status"`
	Result          ValidationResult `json:"result"`
	FirstViolationT *float64         `json:"first_violation_t,omitempty"`
	ViolationCount  int              `json:"violation_count"`
	StartedAt       time.Time        `json:"started_at"`
	FinishedAt      *time.Time       `json:"finished_at,omitempty"`
	ErrorMessage    string           `json:"error_message,omitempty"`
}
