package trajectory

import (
	"math"
	"testing"

	"task202-forceenv/internal/model"
)

func TestDigestDeterministic(t *testing.T) {
	pts := []model.TrajectoryPoint{{T: 1, Joints: []float64{0.1, 0.2}}, {T: 2, Joints: []float64{0.3, 0.4}}}
	smp := []model.ForceSample{{T: 1, FX: 1, FY: 2, FZ: 3, Unit: "N"}}
	d1 := Digest(pts, smp)
	d2 := Digest(pts, smp)
	if d1 != d2 {
		t.Fatalf("digest not deterministic")
	}
	// 内容变化 → 摘要变化
	pts2 := []model.TrajectoryPoint{{T: 1, Joints: []float64{0.11, 0.2}}, {T: 2, Joints: []float64{0.3, 0.4}}}
	if d1 == Digest(pts2, smp) {
		t.Fatalf("digest must change when content changes")
	}
}

func TestInterpolateLinear(t *testing.T) {
	ts := []float64{0, 1, 2}
	vals := [][]float64{{0, 10}, {2, 20}, {4, 40}}
	out, ok := InterpolateLinear(ts, vals, 0.5)
	if !ok {
		t.Fatal("interpolate failed")
	}
	if math.Abs(out[0]-1) > 1e-9 || math.Abs(out[1]-15) > 1e-9 {
		t.Fatalf("midpoint = %v, want [1 15]", out)
	}
	// 越界
	if _, ok := InterpolateLinear(ts, vals, 5); ok {
		t.Fatal("expected out-of-range failure")
	}
}

func TestSortAndValidateRegression(t *testing.T) {
	// 同一时刻两帧关节值不同 → 数据冲突（时间戳歧义）
	pts := []model.TrajectoryPoint{
		{T: 1, Joints: []float64{0.1}},
		{T: 1, Joints: []float64{0.9}},
	}
	if _, err := SortAndValidate(pts); err == nil {
		t.Fatal("expected time conflict error")
	}
	// 乱序输入 → 排序后单调
	sorted, err := SortAndValidate([]model.TrajectoryPoint{{T: 1, Joints: []float64{0}}, {T: 0.5, Joints: []float64{1}}})
	if err != nil || sorted[0].T != 0.5 {
		t.Fatalf("sort failed: %v %+v", err, sorted)
	}
}

func TestSegmenterGap(t *testing.T) {
	pts := []model.TrajectoryPoint{
		{T: 0, Joints: []float64{0}},
		{T: 0.2, Joints: []float64{0}},
		{T: 5.0, Joints: []float64{0}}, // 4.8s 缺口 > 阈值
		{T: 5.2, Joints: []float64{0}},
	}
	s := NewSegmenter(0.5)
	segs := s.Segment(pts)
	if len(segs) < 2 {
		t.Fatalf("expected multiple segments, got %d", len(segs))
	}
	// 第二段应包含缺口
	res := BuildResult("t1", segs, len(pts))
	if res.MaxGapRatio < 0.9 {
		t.Fatalf("expected large gap ratio, got %.3f", res.MaxGapRatio)
	}
}

func TestForceOverLimitDuration(t *testing.T) {
	smp := []model.ForceSample{
		{T: 0, FZ: 100},
		{T: 0.2, FZ: 100},
		{T: 0.4, FZ: 100},
		{T: 0.6, FZ: 5}, // 低于阈值
	}
	a := NewAligner(nil, smp)
	d := a.ForceOverLimitDuration(0.5, 1.0, 50)
	if math.Abs(d-0.4) > 1e-9 {
		t.Fatalf("over-limit duration = %v, want 0.4", d)
	}
}
