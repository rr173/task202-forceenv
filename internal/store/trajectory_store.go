package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"task202-forceenv/internal/model"
)

// TrajectoryStore 轨迹、轨迹点、力采样与采样段仓储。
type TrajectoryStore struct {
	db *sql.DB
}

// NewTrajectoryStore 构造仓储。
func NewTrajectoryStore(db *sql.DB) *TrajectoryStore { return &TrajectoryStore{db: db} }

// Create 创建轨迹。
func (s *TrajectoryStore) Create(t *model.Trajectory) error {
	_, err := s.db.Exec(`INSERT INTO trajectories (id, robot_id, name, digest, dof, status, point_count, sample_count, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		t.ID, t.RobotID, t.Name, t.Digest, t.DOF, string(t.Status), t.PointCount, t.SampleCount,
		t.CreatedAt.Format(time.RFC3339Nano), t.UpdatedAt.Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("insert trajectory: %w", err)
	}
	return nil
}

// Get 读取轨迹。
func (s *TrajectoryStore) Get(id string) (*model.Trajectory, error) {
	row := s.db.QueryRow(`SELECT id, robot_id, name, digest, dof, status, point_count, sample_count, created_at, updated_at FROM trajectories WHERE id=?`, id)
	return scanTrajectory(row)
}

// FindByDigest 按摘要查询轨迹（幂等去重）。
func (s *TrajectoryStore) FindByDigest(digest string) (*model.Trajectory, error) {
	row := s.db.QueryRow(`SELECT id, robot_id, name, digest, dof, status, point_count, sample_count, created_at, updated_at FROM trajectories WHERE digest=? ORDER BY created_at DESC LIMIT 1`, digest)
	return scanTrajectory(row)
}

// List 列出轨迹（按机器人过滤）。
func (s *TrajectoryStore) List(robotID string) ([]model.Trajectory, error) {
	q := `SELECT id, robot_id, name, digest, dof, status, point_count, sample_count, created_at, updated_at FROM trajectories`
	var args []any
	if robotID != "" {
		q += ` WHERE robot_id=?`
		args = append(args, robotID)
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("list trajectories: %w", err)
	}
	defer rows.Close()
	var out []model.Trajectory
	for rows.Next() {
		t, err := scanTrajectory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

// UpdateStatus 更新轨迹状态与统计。
func (s *TrajectoryStore) UpdateStatus(t *model.Trajectory) error {
	res, err := s.db.Exec(`UPDATE trajectories SET status=?, point_count=?, sample_count=?, updated_at=? WHERE id=?`,
		string(t.Status), t.PointCount, t.SampleCount, time.Now().UTC().Format(time.RFC3339Nano), t.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// SetDigest 回填轨迹内容摘要（finalize 时客户端未提供摘要的场景）。
func (s *TrajectoryStore) SetDigest(trajID, digest string) error {
	res, err := s.db.Exec(`UPDATE trajectories SET digest=? WHERE id=?`, digest, trajID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// AddPoints 批量插入轨迹点并返回最新计数。
// 点序号在事务内按已存最大序号连续递增分配，保证多次分批追加同一轨迹时
// 数据库中点序号连续、稳定且保持上传顺序（不会因新批次而重新计算）。
func (s *TrajectoryStore) AddPoints(trajID string, pts []model.TrajectoryPoint) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	base, err := nextSeq(tx, "trajectory_points", trajID)
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO trajectory_points (trajectory_id, seq, t, joints_json) VALUES (?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, p := range pts {
		j, _ := json.Marshal(p.Joints)
		seq := base + i + 1 // 1-based，连续递增
		if _, err := stmt.Exec(trajID, seq, p.T, string(j)); err != nil {
			return fmt.Errorf("insert point: %w", err)
		}
	}
	return tx.Commit()
}

// AddSamples 批量插入力采样。
// 采样序号同样按已存最大序号连续递增分配，语义与 AddPoints 一致。
func (s *TrajectoryStore) AddSamples(trajID string, smp []model.ForceSample) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	base, err := nextSeq(tx, "force_samples", trajID)
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO force_samples (trajectory_id, seq, t, fx, fy, fz, unit) VALUES (?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, sm := range smp {
		seq := base + i + 1
		if _, err := stmt.Exec(trajID, seq, sm.T, sm.FX, sm.FY, sm.FZ, sm.Unit); err != nil {
			return fmt.Errorf("insert sample: %w", err)
		}
	}
	return tx.Commit()
}

// nextSeq 返回某轨迹在某点/采样表中当前的最大序号（无行则 0）。
// 在插入事务内调用，保证序号分配与写入原子、连续。
func nextSeq(tx *sql.Tx, table, trajID string) (int, error) {
	var maxSeq int
	row := tx.QueryRow(`SELECT COALESCE(MAX(seq), 0) FROM `+table+` WHERE trajectory_id=?`, trajID)
	if err := row.Scan(&maxSeq); err != nil {
		return 0, fmt.Errorf("scan max seq for %s: %w", table, err)
	}
	return maxSeq, nil
}

// Points 读取轨迹全部点（按时间升序）。
func (s *TrajectoryStore) Points(trajID string) ([]model.TrajectoryPoint, error) {
	rows, err := s.db.Query(`SELECT id, trajectory_id, seq, t, joints_json FROM trajectory_points WHERE trajectory_id=? ORDER BY t ASC, seq ASC`, trajID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.TrajectoryPoint
	for rows.Next() {
		var p model.TrajectoryPoint
		var jointsJSON string
		if err := rows.Scan(&p.ID, &p.TrajectoryID, &p.Seq, &p.T, &jointsJSON); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(jointsJSON), &p.Joints)
		out = append(out, p)
	}
	return out, rows.Err()
}

// Samples 读取轨迹全部力采样（按时间升序）。
func (s *TrajectoryStore) Samples(trajID string) ([]model.ForceSample, error) {
	rows, err := s.db.Query(`SELECT id, trajectory_id, seq, t, fx, fy, fz, unit FROM force_samples WHERE trajectory_id=? ORDER BY t ASC, seq ASC`, trajID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ForceSample
	for rows.Next() {
		var sm model.ForceSample
		if err := rows.Scan(&sm.ID, &sm.TrajectoryID, &sm.Seq, &sm.T, &sm.FX, &sm.FY, &sm.FZ, &sm.Unit); err != nil {
			return nil, err
		}
		out = append(out, sm)
	}
	return out, rows.Err()
}

// Counts 返回轨迹点与采样数。
func (s *TrajectoryStore) Counts(trajID string) (points int, samples int, err error) {
	if err = s.db.QueryRow(`SELECT COUNT(*) FROM trajectory_points WHERE trajectory_id=?`, trajID).Scan(&points); err != nil {
		return 0, 0, err
	}
	if err = s.db.QueryRow(`SELECT COUNT(*) FROM force_samples WHERE trajectory_id=?`, trajID).Scan(&samples); err != nil {
		return 0, 0, err
	}
	return points, samples, nil
}

// ReplaceSegments 覆盖轨迹的采样段记录。
func (s *TrajectoryStore) ReplaceSegments(trajID string, segs []model.TrajectorySegment) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM trajectory_segments WHERE trajectory_id=?`, trajID); err != nil {
		return err
	}
	for _, sg := range segs {
		if _, err := tx.Exec(`INSERT INTO trajectory_segments (trajectory_id, seg_index, status, t_start, t_end, point_count, gap_ratio) VALUES (?,?,?,?,?,?,?)`,
			trajID, sg.Index, string(sg.Status), sg.TStart, sg.TEnd, sg.PointCount, sg.GapRatio); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Segments 读取轨迹采样段。
func (s *TrajectoryStore) Segments(trajID string) ([]model.TrajectorySegment, error) {
	rows, err := s.db.Query(`SELECT id, trajectory_id, seg_index, status, t_start, t_end, point_count, gap_ratio FROM trajectory_segments WHERE trajectory_id=? ORDER BY seg_index ASC`, trajID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.TrajectorySegment
	for rows.Next() {
		var sg model.TrajectorySegment
		var status string
		if err := rows.Scan(&sg.ID, &sg.TrajectoryID, &sg.Index, &status, &sg.TStart, &sg.TEnd, &sg.PointCount, &sg.GapRatio); err != nil {
			return nil, err
		}
		sg.Status = model.SegmentStatus(status)
		out = append(out, sg)
	}
	return out, rows.Err()
}

func scanTrajectory(sc rowScanner) (*model.Trajectory, error) {
	var t model.Trajectory
	var status, createdAt, updatedAt string
	if err := sc.Scan(&t.ID, &t.RobotID, &t.Name, &t.Digest, &t.DOF, &status, &t.PointCount, &t.SampleCount, &createdAt, &updatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	t.Status = model.TrajectoryStatus(status)
	t.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
	t.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAt)
	return &t, nil
}
