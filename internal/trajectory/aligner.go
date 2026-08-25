package trajectory

import (
	"task202-forceenv/internal/model"
)

// Aligner 把轨迹点与力采样对齐到统一时间网格。
// 验证引擎在网格点上同时检查关节状态、速度、力与碰撞。
type Aligner struct {
	Points  []model.TrajectoryPoint // 排序后的轨迹点
	Samples []model.ForceSample     // 排序后的力采样
}

// NewAligner 构造对齐器。
func NewAligner(points []model.TrajectoryPoint, samples []model.ForceSample) *Aligner {
	return &Aligner{Points: points, Samples: samples}
}

// Grid 返回判定时间网格（按步长从首点到末点）。
func (a *Aligner) Grid(step float64) []float64 {
	if len(a.Points) == 0 {
		return nil
	}
	start := a.Points[0].T
	end := a.Points[len(a.Points)-1].T
	var ts []float64
	for t := start; t <= end+1e-9; t += step {
		ts = append(ts, t)
	}
	// 若步长未精确覆盖末点，补上末点（避免重复追加）
	if last := ts[len(ts)-1]; last < end-1e-9 {
		ts = append(ts, end)
	}
	return ts
}

// JointsAt 在时间 t 处插值关节角。
func (a *Aligner) JointsAt(t float64) ([]float64, bool) {
	ts := make([]float64, len(a.Points))
	vals := make([][]float64, len(a.Points))
	for i, p := range a.Points {
		ts[i] = p.T
		vals[i] = p.Joints
	}
	return InterpolateLinear(ts, vals, t)
}

// ForceAt 在时间 t 处插值 Fz 力。
func (a *Aligner) ForceAt(t float64) (float64, bool) {
	if len(a.Samples) == 0 {
		return 0, false
	}
	ts := make([]float64, len(a.Samples))
	vals := make([]float64, len(a.Samples))
	for i, s := range a.Samples {
		ts[i] = s.T
		vals[i] = s.FZ
	}
	return InterpolateScalar(ts, vals, t)
}

// ForceWindowMax 返回 [t-window, t] 窗口内的最大 Fz 采样值，
// 用于急停窗口判定：力持续超限的累积时间。
func (a *Aligner) ForceWindowMax(t, window float64) (float64, bool) {
	lo := t - window
	var maxF float64
	found := false
	for _, s := range a.Samples {
		if s.T < lo {
			continue
		}
		if s.T > t+1e-9 {
			break
		}
		if !found || s.FZ > maxF {
			maxF = s.FZ
			found = true
		}
	}
	return maxF, found
}

// ForceOverLimitDuration 统计 [t-window, t] 窗口内 Fz 超过阈值的累计时长。
// 语义：从窗口内第一个超限采样到最后一个超限采样的时间跨度
// （要求采样足够密，保守估计连续超限时长）。
// 注意：力恰好等于阈值不算超限，仅严格超过阈值计入累计时长。
func (a *Aligner) ForceOverLimitDuration(t, window, limit float64) float64 {
	if len(a.Samples) == 0 {
		return 0
	}
	lo := t - window
	var overTs []float64
	for _, s := range a.Samples {
		if s.T < lo {
			continue
		}
		if s.T > t+1e-9 {
			break
		}
		if s.FZ > limit {
			overTs = append(overTs, s.T)
		}
	}
	if len(overTs) < 2 {
		return 0
	}
	return overTs[len(overTs)-1] - overTs[0]
}
