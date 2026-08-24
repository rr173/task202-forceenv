package model

// SegmentStatus 采样段状态。
// 排序后按时间连续性切分为段：连续段标记已插值；
// 相邻样本间隔超过阈值产生缺口段；缺口占比过高时该段不可判定（无效）。
type SegmentStatus string

const (
	SegmentUnsorted    SegmentStatus = "unsorted"
	SegmentInterpolated SegmentStatus = "interpolated"
	SegmentGapped      SegmentStatus = "gapped"
	SegmentInvalid     SegmentStatus = "invalid"
)

// TrajectorySegment 轨迹按时间连续性切分出的一个采样段。
type TrajectorySegment struct {
	ID           int           `json:"id"`
	TrajectoryID string        `json:"trajectory_id"`
	Index        int           `json:"index"`
	Status       SegmentStatus `json:"status"`
	TStart       float64       `json:"t_start"`
	TEnd         float64       `json:"t_end"`
	PointCount   int           `json:"point_count"`
	GapRatio     float64       `json:"gap_ratio"` // 段内缺口时间占比 0..1
}

// InterpolateResult 一次插值处理的结果汇总。
type InterpolateResult struct {
	TrajectoryID   string           `json:"trajectory_id"`
	Segments       []TrajectorySegment `json:"segments"`
	Interpolated   bool             `json:"interpolated"`
	Inconclusive   bool             `json:"inconclusive"`    // 存在无效段，验证不可判定
	MaxGapRatio    float64          `json:"max_gap_ratio"`
	GapThreshold   float64          `json:"gap_threshold_sec"`
	TotalPoints    int              `json:"total_points"`
}
