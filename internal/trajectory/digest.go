// Package trajectory 处理轨迹数据的摘要、插值与分段。
package trajectory

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"

	"task202-forceenv/internal/model"
)

// Digest 计算轨迹内容摘要：所有轨迹点与力采样的规范化编码。
// 相同轨迹（内容一致）必然得到相同摘要，用于幂等去重与封存版本识别。
//
// 摘要是纯内容指纹，不依赖点/采样序号（seq 会随分批追加而上移，纳入摘要会令
// 相同内容的轨迹因上传批次划分不同而得到不同摘要，破坏幂等与重启一致性）。
// 编码前按时间稳定排序，保证无论上传顺序或重启读取顺序如何，相同内容恒同摘要。
func Digest(points []model.TrajectoryPoint, samples []model.ForceSample) string {
	sortedPts := make([]model.TrajectoryPoint, len(points))
	copy(sortedPts, points)
	sort.SliceStable(sortedPts, func(i, j int) bool { return sortedPts[i].T < sortedPts[j].T })

	sortedSmp := make([]model.ForceSample, len(samples))
	copy(sortedSmp, samples)
	sort.SliceStable(sortedSmp, func(i, j int) bool { return sortedSmp[i].T < sortedSmp[j].T })

	h := sha256.New()
	for _, p := range sortedPts {
		fmt.Fprintf(h, "p:%.6f", p.T)
		for _, j := range p.Joints {
			fmt.Fprintf(h, ":%.9f", j)
		}
		h.Write([]byte{0x1e})
	}
	h.Write([]byte{0x1f})
	for _, s := range sortedSmp {
		fmt.Fprintf(h, "s:%.6f:%.6f:%.6f:%.6f:%s", s.T, s.FX, s.FY, s.FZ, s.Unit)
		h.Write([]byte{0x1e})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// SortAndValidate 按时间对轨迹点排序并校验一致性。
// 同一时刻出现关节值不同的点视为数据冲突（ErrTimeRegression 语义：时间戳歧义）。
// 返回排序后的点。
func SortAndValidate(points []model.TrajectoryPoint) ([]model.TrajectoryPoint, error) {
	if len(points) == 0 {
		return nil, model.ErrEmptyTrajectory
	}
	sorted := make([]model.TrajectoryPoint, len(points))
	copy(sorted, points)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].T < sorted[j].T })
	for i := 1; i < len(sorted); i++ {
		if sorted[i].T == sorted[i-1].T && !jointsEqual(sorted[i].Joints, sorted[i-1].Joints) {
			return nil, fmt.Errorf("%w: conflicting frames at t=%v", model.ErrTimeRegression, sorted[i].T)
		}
	}
	return sorted, nil
}

func jointsEqual(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SortSamples 按时间对力采样排序。
func SortSamples(samples []model.ForceSample) []model.ForceSample {
	sorted := make([]model.ForceSample, len(samples))
	copy(sorted, samples)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].T < sorted[j].T })
	return sorted
}

// InterpolateLinear 在给定时间序列上做线性插值。
// t 落在 [t0, t1] 内时按比例混合两端的关节角；t 越界返回 (false, nil)。
// 用于把稀疏采样点补成稠密判定网格，也用于力采样与轨迹点的时间对齐。
func InterpolateLinear(ts []float64, values [][]float64, t float64) ([]float64, bool) {
	if len(ts) == 0 || len(values) == 0 {
		return nil, false
	}
	if t < ts[0] || t > ts[len(ts)-1] {
		return nil, false
	}
	// 二分查找最近两个锚点
	hi := sort.SearchFloat64s(ts, t)
	if hi == 0 {
		hi = 1
	}
	if hi >= len(ts) {
		hi = len(ts) - 1
	}
	lo := hi - 1
	if t == ts[lo] || lo == hi {
		return clone(values[lo]), true
	}
	dt := ts[hi] - ts[lo]
	if dt <= 0 {
		return clone(values[lo]), true
	}
	alpha := (t - ts[lo]) / dt
	a := values[lo]
	b := values[hi]
	out := make([]float64, len(a))
	for i := range a {
		out[i] = a[i] + (b[i]-a[i])*alpha
	}
	return out, true
}

// InterpolateScalar 标量线性插值。
func InterpolateScalar(ts []float64, values []float64, t float64) (float64, bool) {
	vec := make([][]float64, len(values))
	for i, v := range values {
		vec[i] = []float64{v}
	}
	out, ok := InterpolateLinear(ts, vec, t)
	if !ok {
		return 0, false
	}
	return out[0], true
}

// EstimateVelocity 由相邻插值点估计关节角速度（rad/s），
// 返回与时间网格对齐的速度矩阵。
func EstimateVelocity(ts []float64, values [][]float64) [][]float64 {
	n := len(ts)
	out := make([][]float64, n)
	if n == 0 {
		return out
	}
	dof := len(values[0])
	out[0] = make([]float64, dof)
	for i := 1; i < n; i++ {
		out[i] = make([]float64, dof)
		dt := ts[i] - ts[i-1]
		if dt <= 0 {
			continue
		}
		for j := 0; j < dof; j++ {
			out[i][j] = (values[i][j] - values[i-1][j]) / dt
		}
	}
	return out
}

func clone(v []float64) []float64 {
	out := make([]float64, len(v))
	copy(out, v)
	return out
}

// GaussianSigma 返回给定窗口下的平滑核宽度（供验证引擎可选平滑使用）。
func GaussianSigma(dt float64) float64 {
	return math.Max(dt*0.5, 1e-3)
}
