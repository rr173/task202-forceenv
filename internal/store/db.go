// Package store 提供 SQLite 持久化：建表迁移与各实体仓储。
package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Open 打开（必要时创建）SQLite 数据库并执行迁移。
// dsn 形如 "file:xxx.db" 或 "xxx.db"。
func Open(dsn string) (*sql.DB, error) {
	if dsn == "" {
		dsn = "forceenv.db"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1) // modernc sqlite 单写者，串行化避免 SQLITE_BUSY
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

// migrate 执行幂等建表。所有表使用 IF NOT EXISTS，重启安全。
func migrate(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS robots (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			dof INTEGER NOT NULL,
			status TEXT NOT NULL,
			version INTEGER NOT NULL,
			joint_limits_json TEXT NOT NULL,
			max_joint_speed REAL NOT NULL,
			max_force_z REAL NOT NULL,
			estop_window_sec REAL NOT NULL,
			link_lengths_json TEXT NOT NULL,
			tool_offset_json TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS envelopes (
			id TEXT PRIMARY KEY,
			robot_id TEXT NOT NULL,
			name TEXT NOT NULL,
			version INTEGER NOT NULL,
			status TEXT NOT NULL,
			notes TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			published_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS envelope_bodies (
			id TEXT PRIMARY KEY,
			envelope_id TEXT NOT NULL,
			name TEXT NOT NULL,
			shape TEXT NOT NULL,
			params_json TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS trajectories (
			id TEXT PRIMARY KEY,
			robot_id TEXT NOT NULL,
			name TEXT NOT NULL,
			digest TEXT NOT NULL,
			dof INTEGER NOT NULL,
			status TEXT NOT NULL,
			point_count INTEGER NOT NULL DEFAULT 0,
			sample_count INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS trajectory_points (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			trajectory_id TEXT NOT NULL,
			seq INTEGER NOT NULL,
			t REAL NOT NULL,
			joints_json TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS force_samples (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			trajectory_id TEXT NOT NULL,
			seq INTEGER NOT NULL,
			t REAL NOT NULL,
			fx REAL NOT NULL,
			fy REAL NOT NULL,
			fz REAL NOT NULL,
			unit TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS trajectory_segments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			trajectory_id TEXT NOT NULL,
			seg_index INTEGER NOT NULL,
			status TEXT NOT NULL,
			t_start REAL NOT NULL,
			t_end REAL NOT NULL,
			point_count INTEGER NOT NULL,
			gap_ratio REAL NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS validation_runs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			trajectory_id TEXT NOT NULL,
			envelope_id TEXT NOT NULL,
			envelope_version INTEGER NOT NULL,
			robot_version INTEGER NOT NULL,
			status TEXT NOT NULL,
			result TEXT NOT NULL,
			first_violation_t REAL,
			violation_count INTEGER NOT NULL DEFAULT 0,
			started_at TEXT NOT NULL,
			finished_at TEXT,
			error_message TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS violations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			run_id INTEGER NOT NULL,
			seq INTEGER NOT NULL,
			t REAL NOT NULL,
			vtype TEXT NOT NULL,
			joint_index INTEGER NOT NULL DEFAULT -1,
			expected REAL,
			actual REAL,
			body_name TEXT NOT NULL DEFAULT '',
			detail TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_points_traj ON trajectory_points(trajectory_id)`,
		`CREATE INDEX IF NOT EXISTS idx_samples_traj ON force_samples(trajectory_id)`,
		`CREATE INDEX IF NOT EXISTS idx_violations_run ON violations(run_id)`,
		`CREATE INDEX IF NOT EXISTS idx_runs_traj ON validation_runs(trajectory_id)`,
		`CREATE INDEX IF NOT EXISTS idx_segments_traj ON trajectory_segments(trajectory_id)`,
		`CREATE INDEX IF NOT EXISTS idx_env_robot ON envelopes(robot_id)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("exec schema stmt: %w", err)
		}
	}
	return nil
}
