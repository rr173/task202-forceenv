package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"task202-forceenv/internal/model"
)

// RobotStore 机器人配置仓储。
type RobotStore struct {
	db *sql.DB
}

// NewRobotStore 构造仓储。
func NewRobotStore(db *sql.DB) *RobotStore { return &RobotStore{db: db} }

// Create 插入机器人。
func (s *RobotStore) Create(r *model.RobotConfig) error {
	limits, _ := json.Marshal(r.JointLimits)
	links, _ := json.Marshal(r.LinkLengths)
	tool, _ := json.Marshal(r.ToolOffset)
	_, err := s.db.Exec(`INSERT INTO robots
		(id, name, dof, status, version, joint_limits_json, max_joint_speed, max_force_z, estop_window_sec, link_lengths_json, tool_offset_json, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.ID, r.Name, r.DOF, string(r.Status), r.Version, string(limits), r.MaxJointSpeed, r.MaxForceZ, r.EstopWindowSec,
		string(links), string(tool), r.CreatedAt.Format(time.RFC3339Nano), r.UpdatedAt.Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("insert robot: %w", err)
	}
	return nil
}

// Update 更新机器人（乐观锁：校验 version 不变）。
func (s *RobotStore) Update(r *model.RobotConfig, expectedVersion int) error {
	limits, _ := json.Marshal(r.JointLimits)
	links, _ := json.Marshal(r.LinkLengths)
	tool, _ := json.Marshal(r.ToolOffset)
	res, err := s.db.Exec(`UPDATE robots SET
		name=?, status=?, version=?, joint_limits_json=?, max_joint_speed=?, max_force_z=?, estop_window_sec=?, link_lengths_json=?, tool_offset_json=?, updated_at=?
		WHERE id=? AND version=?`,
		r.Name, string(r.Status), r.Version-1, string(limits), r.MaxJointSpeed, r.MaxForceZ, r.EstopWindowSec,
		string(links), string(tool), r.UpdatedAt.Format(time.RFC3339Nano), r.ID, expectedVersion)
	if err != nil {
		return fmt.Errorf("update robot: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrConflict
	}
	return nil
}

// Get 按 ID 读取机器人。
func (s *RobotStore) Get(id string) (*model.RobotConfig, error) {
	row := s.db.QueryRow(`SELECT id, name, dof, status, version, joint_limits_json, max_joint_speed, max_force_z, estop_window_sec, link_lengths_json, tool_offset_json, created_at, updated_at FROM robots WHERE id=?`, id)
	return scanRobot(row)
}

// List 列出机器人（可按状态过滤）。
func (s *RobotStore) List(status *model.RobotStatus) ([]model.RobotConfig, error) {
	q := `SELECT id, name, dof, status, version, joint_limits_json, max_joint_speed, max_force_z, estop_window_sec, link_lengths_json, tool_offset_json, created_at, updated_at FROM robots`
	var args []any
	if status != nil {
		q += ` WHERE status=?`
		args = append(args, string(*status))
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("list robots: %w", err)
	}
	defer rows.Close()
	var out []model.RobotConfig
	for rows.Next() {
		r, err := scanRobot(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRobot(sc rowScanner) (*model.RobotConfig, error) {
	var r model.RobotConfig
	var limitsJSON, linksJSON, toolJSON string
	var status, createdAt, updatedAt string
	if err := sc.Scan(&r.ID, &r.Name, &r.DOF, &status, &r.Version, &limitsJSON, &r.MaxJointSpeed, &r.MaxForceZ, &r.EstopWindowSec, &linksJSON, &toolJSON, &createdAt, &updatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	_ = json.Unmarshal([]byte(limitsJSON), &r.JointLimits)
	_ = json.Unmarshal([]byte(linksJSON), &r.LinkLengths)
	_ = json.Unmarshal([]byte(toolJSON), &r.ToolOffset)
	r.Status = model.RobotStatus(status)
	r.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
	r.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAt)
	return &r, nil
}
