package trajectory

import (
	"task202-forceenv/internal/model"
)

// Segmenter 按时间连续性把轨迹切分为采样段。
// gapThreshold 为相邻样本最大允许间隔；超过即视为缺口。
type Segmenter struct {
	GapThreshold float64
}

// NewSegmenter 构造分段器。
func NewSegmenter(gapThreshold float64) *Segmenter {
	return &Segmenter{GapThreshold: gapThreshold}
}

// Segment 切分轨迹点并计算每段状态。
// 段状态判定：
//   - 单点段：视为缺口（无法插值），gap_ratio=1；
//   - 段内总缺口时间占比 > 0.5 → invalid（不可判定）；
//   - 否则 interpolated；段起点与上段之间的间隔若超阈值，段标记为 gapped（保留，但影响缺口统计）。
func (s *Segmenter) Segment(points []model.TrajectoryPoint) []model.TrajectorySegment {
	if len(points) == 0 {
		return nil
	}
	var segs []model.TrajectorySegment
	idx := 0
	segStart := points[0].T
	segCount := 0
	gapTotal := 0.0
	prevT := points[0].T
	flush := func(endT float64) {
		ratio := 0.0
		if segCount > 1 {
			span := endT - segStart
			if span > 0 {
				ratio = gapTotal / span
			}
		} else {
			ratio = 1.0
		}
		status := model.SegmentInterpolated
		if ratio > 0.5 || segCount < 2 {
			status = model.SegmentInvalid
		} else if gapTotal > 0 {
			status = model.SegmentGapped
		}
		segs = append(segs, model.TrajectorySegment{
			Index:      len(segs),
			Status:     status,
			TStart:     segStart,
			TEnd:       endT,
			PointCount: segCount,
			GapRatio:   ratio,
		})
		idx = 0
	}
	for i := 1; i < len(points); i++ {
		dt := points[i].T - prevT
		if idx == 0 {
			segStart = points[i-1].T
			segCount = 1
			gapTotal = 0.0
		}
		if dt > s.GapThreshold {
			gapTotal += dt
			flush(points[i-1].T)
			segStart = points[i].T
			segCount = 1
			gapTotal = 0.0
			idx = 0
		} else {
			segCount++
			idx++
		}
		prevT = points[i].T
	}
	flush(points[len(points)-1].T)
	return segs
}

// BuildResult 汇总分段结果。
// 任何段为 invalid 时整体不可判定（inconclusive）。
func BuildResult(trajectoryID string, segments []model.TrajectorySegment, totalPoints int) model.InterpolateResult {
	res := model.InterpolateResult{
		TrajectoryID: trajectoryID,
		Segments:     segments,
		TotalPoints:  totalPoints,
		Interpolated: len(segments) > 0,
	}
	maxGap := 0.0
	for _, sg := range segments {
		if sg.GapRatio > maxGap {
			maxGap = sg.GapRatio
		}
		if sg.Status == model.SegmentInvalid {
			res.Inconclusive = true
		}
	}
	res.MaxGapRatio = maxGap
	return res
}
