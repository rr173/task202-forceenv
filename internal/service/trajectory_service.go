package service

import (
	"time"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/store"
	"task202-forceenv/internal/trajectory"
)

// TrajectoryService 轨迹接收、排序、插值与状态流转。
type TrajectoryService struct {
	store      *store.TrajectoryStore
	robotStore *store.RobotStore
}

// NewTrajectoryService 构造服务。
func NewTrajectoryService(st *store.TrajectoryStore, rs *store.RobotStore) *TrajectoryService {
	return &TrajectoryService{store: st, robotStore: rs}
}

// Create 创建轨迹（摘要幂等：相同内容返回已有轨迹）。
// 已封存轨迹只允许新验证版本——相同摘要再次上传会创建新轨迹而非改写旧记录。
func (s *TrajectoryService) Create(robotID, name, digest string, dof int) (*model.Trajectory, error) {
	if _, err := s.robotStore.Get(robotID); err != nil {
		return nil, err
	}
	if digest != "" {
		if existing, err := s.store.FindByDigest(digest); err == nil {
			// 未封存轨迹可幂等复用：相同摘要返回既有记录。
			if existing.Status != model.TrajectoryArchived {
				return existing, nil
			}
			// 已封存：派生新验证版本，落到下方新建分支。
		}
	}
	now := time.Now().UTC()
	t := &model.Trajectory{
		ID:        NewID("traj"),
		RobotID:   robotID,
		Name:      name,
		Digest:    digest,
		DOF:       dof,
		Status:    model.TrajectoryUploading,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.Create(t); err != nil {
		return nil, err
	}
	return t, nil
}

// Get 读取轨迹。
func (s *TrajectoryService) Get(id string) (*model.Trajectory, error) { return s.store.Get(id) }

// List 列出轨迹。
func (s *TrajectoryService) List(robotID string) ([]model.Trajectory, error) {
	return s.store.List(robotID)
}

// AddPoints 追加轨迹点（仅上传中状态；逐点校验 DOF 与时间非负）。
func (s *TrajectoryService) AddPoints(trajID string, pts []model.TrajectoryPoint) (*model.Trajectory, error) {
	t, err := s.store.Get(trajID)
	if err != nil {
		return nil, err
	}
	if t.Status != model.TrajectoryUploading {
		return nil, model.ErrInvalidState
	}
	for i := range pts {
		if err := pts[i].Validate(t.DOF); err != nil {
			return nil, err
		}
		pts[i].TrajectoryID = trajID
		pts[i].Seq = i
	}
	if err := s.store.AddPoints(trajID, pts); err != nil {
		return nil, err
	}
	t.PointCount, _, _ = s.store.Counts(trajID)
	t.UpdatedAt = time.Now().UTC()
	_ = s.store.UpdateStatus(t)
	return t, nil
}

// AddSamples 追加力采样（仅上传中状态；校验单位）。
func (s *TrajectoryService) AddSamples(trajID string, smp []model.ForceSample) (*model.Trajectory, error) {
	t, err := s.store.Get(trajID)
	if err != nil {
		return nil, err
	}
	if t.Status != model.TrajectoryUploading {
		return nil, model.ErrInvalidState
	}
	for i := range smp {
		if err := smp[i].Validate(); err != nil {
			return nil, err
		}
		smp[i].TrajectoryID = trajID
		smp[i].Seq = i
	}
	if err := s.store.AddSamples(trajID, smp); err != nil {
		return nil, err
	}
	_, t.SampleCount, _ = s.store.Counts(trajID)
	t.UpdatedAt = time.Now().UTC()
	_ = s.store.UpdateStatus(t)
	return t, nil
}

// Finalize 完成上传：校验时间单调与 DOF 一致，转入待验证。
func (s *TrajectoryService) Finalize(trajID string) (*model.Trajectory, error) {
	t, err := s.store.Get(trajID)
	if err != nil {
		return nil, err
	}
	if t.Status != model.TrajectoryUploading {
		return nil, model.ErrInvalidState
	}
	pts, err := s.store.Points(trajID)
	if err != nil {
		return nil, err
	}
	if len(pts) == 0 {
		return nil, model.ErrEmptyTrajectory
	}
	if _, err := trajectory.SortAndValidate(pts); err != nil {
		return nil, err // 时间倒退拒绝
	}
	// 客户端未提供摘要时，按轨迹内容计算并回填（幂等与封存版本识别依赖摘要）
	if t.Digest == "" {
		samples, err := s.store.Samples(trajID)
		if err != nil {
			return nil, err
		}
		t.Digest = trajectory.Digest(pts, samples)
		if err := s.store.SetDigest(trajID, t.Digest); err != nil {
			return nil, err
		}
	}
	t.Status = model.TrajectoryPending
	t.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateStatus(t); err != nil {
		return nil, err
	}
	return t, nil
}

// Interpolate 执行分段与插值：切分采样段、标记缺口/无效，返回结果。
func (s *TrajectoryService) Interpolate(trajID string, gapThreshold float64) (*model.InterpolateResult, error) {
	if _, err := s.store.Get(trajID); err != nil {
		return nil, err
	}
	pts, err := s.store.Points(trajID)
	if err != nil {
		return nil, err
	}
	if len(pts) == 0 {
		return nil, model.ErrEmptyTrajectory
	}
	sorted, err := trajectory.SortAndValidate(pts)
	if err != nil {
		return nil, err
	}
	if gapThreshold <= 0 {
		gapThreshold = 0.5 // 默认 500ms
	}
	seg := trajectory.NewSegmenter(gapThreshold)
	segs := seg.Segment(sorted)
	res := trajectory.BuildResult(trajID, segs, len(sorted))
	if err := s.store.ReplaceSegments(trajID, segs); err != nil {
		return nil, err
	}
	return &res, nil
}

// Segments 读取轨迹采样段。
func (s *TrajectoryService) Segments(trajID string) ([]model.TrajectorySegment, error) {
	return s.store.Segments(trajID)
}

// Archive 封存轨迹（通过/违规后可封存，封存后只读）。
func (s *TrajectoryService) Archive(trajID string) (*model.Trajectory, error) {
	t, err := s.store.Get(trajID)
	if err != nil {
		return nil, err
	}
	if t.Status == model.TrajectoryArchived {
		return nil, model.ErrAlreadyArchived
	}
	if t.Status != model.TrajectoryPassed && t.Status != model.TrajectoryViolated {
		return nil, model.ErrNotArchivable
	}
	t.Status = model.TrajectoryArchived
	t.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateStatus(t); err != nil {
		return nil, err
	}
	return t, nil
}
