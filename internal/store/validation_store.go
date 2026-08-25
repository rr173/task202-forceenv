package store

import (
	"database/sql"
	"fmt"
	"time"

	"task202-forceenv/internal/model"
)

// ValidationStore 验证运行与违规证据仓储。
type ValidationStore struct {
	db *sql.DB
}

// NewValidationStore 构造仓储。
func NewValidationStore(db *sql.DB) *ValidationStore { return &ValidationStore{db: db} }

// CreateRun 创建验证运行（trajectory_id + running 唯一约束由应用层保证）。
func (s *ValidationStore) CreateRun(r *model.ValidationRun) error {
	_, err := s.db.Exec(`INSERT INTO validation_runs
		(trajectory_id, envelope_id, envelope_version, robot_version, status, result, first_violation_t, violation_count, started_at, finished_at, error_message)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		r.TrajectoryID, r.EnvelopeID, r.EnvelopeVersion, r.RobotVersion, string(r.Status), string(r.Result),
		r.FirstViolationT, r.ViolationCount, r.StartedAt.Format(time.RFC3339Nano), fmtTimePtr(r.FinishedAt), r.ErrorMessage)
	if err != nil {
		return fmt.Errorf("insert validation run: %w", err)
	}
	return nil
}

// GetRun 读取验证运行。
func (s *ValidationStore) GetRun(id int) (*model.ValidationRun, error) {
	row := s.db.QueryRow(`SELECT id, trajectory_id, envelope_id, envelope_version, robot_version, status, result, first_violation_t, violation_count, started_at, finished_at, error_message FROM validation_runs WHERE id=?`, id)
	return scanRun(row)
}

// RunningRun 返回某轨迹当前 running 的运行；无则返回 ErrNotFound。
func (s *ValidationStore) RunningRun(trajectoryID string) (*model.ValidationRun, error) {
	row := s.db.QueryRow(`SELECT id, trajectory_id, envelope_id, envelope_version, robot_version, status, result, first_violation_t, violation_count, started_at, finished_at, error_message
		FROM validation_runs WHERE trajectory_id=? AND status=? ORDER BY started_at DESC LIMIT 1`, trajectoryID, string(model.ValidationRunning))
	return scanRun(row)
}

// FinishRun 完成运行：写入结论、违规数、首个违规时刻与结束时间。
func (s *ValidationStore) FinishRun(r *model.ValidationRun) error {
	now := time.Now().UTC()
	res, err := s.db.Exec(`UPDATE validation_runs SET status=?, result=?, first_violation_t=?, violation_count=?, finished_at=?, error_message=? WHERE id=?`,
		string(r.Status), string(r.Result), r.FirstViolationT, r.ViolationCount, now.Format(time.RFC3339Nano), r.ErrorMessage, r.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// AddViolations 批量插入违规证据。
// joint_index 以零为索引（与验证结果一致）；-1 表示非关节违规，与库表 DEFAULT -1 对齐。
func (s *ValidationStore) AddViolations(runID int, vs []model.Violation) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, v := range vs {
		if _, err := tx.Exec(`INSERT INTO violations (run_id, seq, t, vtype, joint_index, expected, actual, body_name, detail) VALUES (?,?,?,?,?,?,?,?,?)`,
			runID, v.Seq, v.T, string(v.Type), v.JointIndex, v.Expected, v.Actual, v.BodyName, v.Detail); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Violations 读取某运行的违规列表（按时间升序）。joint_index 原样回填（零索引）。
func (s *ValidationStore) Violations(runID int) ([]model.Violation, error) {
	rows, err := s.db.Query(`SELECT id, run_id, seq, t, vtype, joint_index, expected, actual, body_name, detail FROM violations WHERE run_id=? ORDER BY t ASC, seq ASC`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Violation
	for rows.Next() {
		var v model.Violation
		var vtype string
		var ji int
		var expected, actual *float64
		if err := rows.Scan(&v.ID, &v.RunID, &v.Seq, &v.T, &vtype, &ji, &expected, &actual, &v.BodyName, &v.Detail); err != nil {
			return nil, err
		}
		v.Type = model.ViolationType(vtype)
		v.JointIndex = ji
		if expected != nil {
			v.Expected = *expected
		}
		if actual != nil {
			v.Actual = *actual
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// RunsByTrajectory 列出某轨迹的全部验证运行。
func (s *ValidationStore) RunsByTrajectory(trajID string) ([]model.ValidationRun, error) {
	rows, err := s.db.Query(`SELECT id, trajectory_id, envelope_id, envelope_version, robot_version, status, result, first_violation_t, violation_count, started_at, finished_at, error_message
		FROM validation_runs WHERE trajectory_id=? ORDER BY started_at DESC`, trajID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ValidationRun
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

func scanRun(sc rowScanner) (*model.ValidationRun, error) {
	var r model.ValidationRun
	var status, result, startedAt string
	var finishedAt *string
	var firstT *float64
	if err := sc.Scan(&r.ID, &r.TrajectoryID, &r.EnvelopeID, &r.EnvelopeVersion, &r.RobotVersion, &status, &result, &firstT, &r.ViolationCount, &startedAt, &finishedAt, &r.ErrorMessage); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	r.Status = model.ValidationStatus(status)
	r.Result = model.ValidationResult(result)
	r.FirstViolationT = firstT
	r.StartedAt, _ = time.Parse(time.RFC3339Nano, startedAt)
	if finishedAt != nil {
		if t, err := time.Parse(time.RFC3339Nano, *finishedAt); err == nil {
			r.FinishedAt = &t
		}
	}
	return &r, nil
}
