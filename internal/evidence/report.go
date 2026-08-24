// Package evidence 输出违规证据：把验证运行、机器人版本、包络版本与
// 违规列表绑定为不可变的证据报告，支持结构化 JSON 与可导出的 Markdown 文档。
package evidence

import (
	"fmt"
	"strings"
	"time"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/safety"
)

// Report 一次验证的证据报告。
// 所有引用（机器人版本、包络版本、运行结果）均为不可变快照语义：
// 后续任何配置修改都不会改变已生成的报告内容。
type Report struct {
	RunID           int                `json:"run_id"`
	TrajectoryID    string             `json:"trajectory_id"`
	RobotID         string             `json:"robot_id"`
	RobotVersion    int                `json:"robot_version"`
	EnvelopeID      string             `json:"envelope_id"`
	EnvelopeVersion int                `json:"envelope_version"`
	Result          model.ValidationResult `json:"result"`
	ViolationCount  int                `json:"violation_count"`
	FirstViolationT *float64           `json:"first_violation_t,omitempty"`
	GeneratedAt     time.Time          `json:"generated_at"`
	Violations      []model.Violation  `json:"violations"`
}

// BuildReport 由运行与违规列表构造证据报告。
func BuildReport(run *model.ValidationRun, violations []model.Violation) *Report {
	r := &Report{
		RunID:           run.ID,
		TrajectoryID:    run.TrajectoryID,
		RobotID:         "",
		RobotVersion:    run.RobotVersion,
		EnvelopeID:      run.EnvelopeID,
		EnvelopeVersion: run.EnvelopeVersion,
		Result:          run.Result,
		ViolationCount:  len(violations),
		GeneratedAt:     time.Now().UTC(),
		Violations:      violations,
	}
	r.FirstViolationT = run.FirstViolationT
	return r
}

// WithRobot 绑定机器人标识（供报告溯源）。
func (r *Report) WithRobot(robotID string) *Report {
	r.RobotID = robotID
	return r
}

// First 返回最早时刻的违规证据。
func (r *Report) First() *model.Violation { return safety.FirstViolation(r.Violations) }

// Markdown 渲染为可导出/可打印的证据文档。
func (r *Report) Markdown() string {
	var b strings.Builder
	b.WriteString("# 力控轨迹安全验证证据报告\n\n")
	fmt.Fprintf(&b, "- 验证运行: #%d\n", r.RunID)
	fmt.Fprintf(&b, "- 轨迹: `%s`\n", r.TrajectoryID)
	if r.RobotID != "" {
		fmt.Fprintf(&b, "- 机器人: `%s` (version %d)\n", r.RobotID, r.RobotVersion)
	}
	fmt.Fprintf(&b, "- 安全包络: `%s` (version %d)\n", r.EnvelopeID, r.EnvelopeVersion)
	fmt.Fprintf(&b, "- 结论: **%s**\n", r.Result)
	fmt.Fprintf(&b, "- 违规数: %d\n", r.ViolationCount)
	fmt.Fprintf(&b, "- 生成时间: %s\n\n", r.GeneratedAt.Format(time.RFC3339))
	if r.FirstViolationT != nil {
		fmt.Fprintf(&b, "## 首个违规\n\n`t=%.3fs` — %s\n\n", *r.FirstViolationT, r.describe(r.First()))
	}
	if len(r.Violations) > 0 {
		b.WriteString("## 违规明细\n\n")
		b.WriteString("| # | t(s) | 类型 | 详情 |\n")
		b.WriteString("|---|------|------|------|\n")
		for i := range r.Violations {
			v := &r.Violations[i]
			fmt.Fprintf(&b, "| %d | %.3f | %s | %s |\n", i+1, v.T, v.Type, safety.Describe(*v))
		}
	}
	return b.String()
}

func (r *Report) describe(v *model.Violation) string {
	if v == nil {
		return "—"
	}
	return safety.Describe(*v)
}
