package safety

import (
	"fmt"
	"strings"

	"task202-forceenv/internal/model"
)

// Summarize 生成违规证据的人类可读摘要，供 API 返回与 --smoke-test 断言。
func Summarize(typ model.ViolationType) string {
	switch typ {
	case model.ViolationJointLimit:
		return "joint angle exceeds limit"
	case model.ViolationJointSpeed:
		return "joint speed exceeds limit"
	case model.ViolationForceLimit:
		return "force exceeds threshold"
	case model.ViolationCollision:
		return "collision with forbidden body"
	case model.ViolationEstopWindow:
		return "force over limit beyond estop window"
	case model.ViolationGapInconclusive:
		return "sampling gap inconclusive"
	}
	return "unknown"
}

// FirstViolation 返回首个（最早时刻）违规；无违规返回 nil。
func FirstViolation(vs []model.Violation) *model.Violation {
	if len(vs) == 0 {
		return nil
	}
	first := vs[0]
	for i := 1; i < len(vs); i++ {
		if vs[i].T < first.T {
			first = vs[i]
		}
	}
	return &first
}

// Describe 描述一条违规（含上下文信息），用于证据导出。
// joint_index 以零为索引；-1 哨兵表示非关节违规，不打印关节号。
func Describe(v model.Violation) string {
	var b strings.Builder
	fmt.Fprintf(&b, "t=%.3fs %s", v.T, Summarize(v.Type))
	if v.BodyName != "" {
		fmt.Fprintf(&b, " body=%s", v.BodyName)
	}
	if v.JointIndex >= 0 {
		fmt.Fprintf(&b, " joint=%d", v.JointIndex)
	}
	if v.Detail != "" {
		fmt.Fprintf(&b, " (%s)", v.Detail)
	}
	return b.String()
}
