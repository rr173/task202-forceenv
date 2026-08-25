package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"task202-forceenv/internal/model"
)

// EnvelopeStore 安全包络仓储。
type EnvelopeStore struct {
	db *sql.DB
}

// NewEnvelopeStore 构造仓储。
func NewEnvelopeStore(db *sql.DB) *EnvelopeStore { return &EnvelopeStore{db: db} }

// Create 插入包络（含禁入体，事务内完成）。
func (s *EnvelopeStore) Create(e *model.SafetyEnvelope) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`INSERT INTO envelopes (id, robot_id, name, version, status, notes, created_at, published_at) VALUES (?,?,?,?,?,?,?,?)`,
		e.ID, e.RobotID, e.Name, e.Version, string(e.Status), e.Notes, e.CreatedAt.Format(time.RFC3339Nano), nil); err != nil {
		return fmt.Errorf("insert envelope: %w", err)
	}
	for i := range e.Bodies {
		if err := insertBodyTx(tx, &e.Bodies[i]); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Update 更新包络元信息（草稿专用）。
func (s *EnvelopeStore) Update(e *model.SafetyEnvelope, expectedVersion int) error {
	res, err := s.db.Exec(`UPDATE envelopes SET name=?, version=?, status=?, notes=?, published_at=? WHERE id=? AND version=?`,
		e.Name, e.Version, string(e.Status), e.Notes, fmtTimePtr(e.PublishedAt), e.ID, expectedVersion)
	if err != nil {
		return fmt.Errorf("update envelope: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrConflict
	}
	return nil
}

// Get 读取包络（含禁入体）。
func (s *EnvelopeStore) Get(id string) (*model.SafetyEnvelope, error) {
	var e model.SafetyEnvelope
	var status, createdAt string
	var publishedAt *string
	err := s.db.QueryRow(`SELECT id, robot_id, name, version, status, notes, created_at, published_at FROM envelopes WHERE id=?`, id).
		Scan(&e.ID, &e.RobotID, &e.Name, &e.Version, &status, &e.Notes, &createdAt, &publishedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	e.Status = model.EnvelopeStatus(status)
	e.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
	if publishedAt != nil {
		if t, err := time.Parse(time.RFC3339Nano, *publishedAt); err == nil {
			e.PublishedAt = &t
		}
	}
	bodies, err := s.listBodies(id)
	if err != nil {
		return nil, err
	}
	e.Bodies = bodies
	return &e, nil
}

// List 列出包络（按机器人过滤，可选状态过滤）。
func (s *EnvelopeStore) List(robotID string, status *model.EnvelopeStatus) ([]model.SafetyEnvelope, error) {
	q := `SELECT id, robot_id, name, version, status, notes, created_at, published_at FROM envelopes WHERE 1=1`
	var args []any
	if robotID != "" {
		q += ` AND robot_id=?`
		args = append(args, robotID)
	}
	if status != nil {
		q += ` AND status=?`
		args = append(args, string(*status))
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("list envelopes: %w", err)
	}
	// 先收集元信息并关闭 rows，避免 MaxOpenConns(1) 下迭代中再查询导致死锁
	type meta struct {
		e           model.SafetyEnvelope
		publishedAt *string
	}
	var metas []meta
	for rows.Next() {
		var e model.SafetyEnvelope
		var st, createdAt string
		var publishedAt *string
		if err := rows.Scan(&e.ID, &e.RobotID, &e.Name, &e.Version, &st, &e.Notes, &createdAt, &publishedAt); err != nil {
			rows.Close()
			return nil, err
		}
		e.Status = model.EnvelopeStatus(st)
		e.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
		metas = append(metas, meta{e: e, publishedAt: publishedAt})
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]model.SafetyEnvelope, 0, len(metas))
	for _, m := range metas {
		if m.publishedAt != nil {
			if t, err := time.Parse(time.RFC3339Nano, *m.publishedAt); err == nil {
				m.e.PublishedAt = &t
			}
		}
		bodies, err := s.listBodies(m.e.ID)
		if err != nil {
			return nil, err
		}
		m.e.Bodies = bodies
		out = append(out, m.e)
	}
	return out, nil
}

// Active 返回某机器人的当前生效包络。
func (s *EnvelopeStore) Active(robotID string) (*model.SafetyEnvelope, error) {
	status := model.EnvelopeActive
	envs, err := s.List(robotID, &status)
	if err != nil {
		return nil, err
	}
	if len(envs) == 0 {
		return nil, model.ErrEnvelopeNotActive
	}
	// 取最新发布的生效包络
	latest := envs[0]
	for i := 1; i < len(envs); i++ {
		if envs[i].PublishedAt != nil && latest.PublishedAt != nil && envs[i].PublishedAt.After(*latest.PublishedAt) {
			latest = envs[i]
		}
	}
	return &latest, nil
}

// AddBody 向草稿包络追加禁入体。
func (s *EnvelopeStore) AddBody(e *model.SafetyEnvelope, b *model.EnvelopeBody) error {
	if e.Status != model.EnvelopeDraft {
		return model.ErrPublishedModify
	}
	if err := b.Validate(); err != nil {
		return err
	}
	if err := insertBodyTx(s.db, b); err != nil {
		return err
	}
	e.Bodies = append(e.Bodies, *b)
	return nil
}

// DeleteBody 从草稿包络删除禁入体。
func (s *EnvelopeStore) DeleteBody(e *model.SafetyEnvelope, bodyID string) error {
	if e.Status != model.EnvelopeDraft {
		return model.ErrPublishedModify
	}
	res, err := s.db.Exec(`DELETE FROM envelope_bodies WHERE id=? AND envelope_id=?`, bodyID, e.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrBodyNotFound
	}
	kept := e.Bodies[:0]
	for _, b := range e.Bodies {
		if b.ID != bodyID {
			kept = append(kept, b)
		}
	}
	e.Bodies = kept
	return nil
}

// Activate 在单个事务内原子完成"发布候选"：
//  1. 将该机器人当前所有 active 包络降级为 superseded（保持全局唯一 active 不变量）；
//  2. 将目标草稿包络置为 active 并打上发布时间。
//
// 仅期望该草稿当前为 draft（由调用方在持锁时校验）。事务保证了降级与激活不可分割，
// 即便外部并发调用交错，最终也只会有一个 active 包络存在。
func (s *EnvelopeStore) Activate(env *model.SafetyEnvelope) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	// 先降级该机器人所有现存 active 包络（防止并发发布产生多个 active）
	if _, err := tx.Exec(`UPDATE envelopes SET status=? WHERE robot_id=? AND status=?`,
		string(model.EnvelopeSuperseded), env.RobotID, string(model.EnvelopeActive)); err != nil {
		return fmt.Errorf("supersede active envelopes: %w", err)
	}
	// 再激活目标草稿（乐观锁：仅当仍为 draft 时生效，避免复活已被取代的版本）
	res, err := tx.Exec(`UPDATE envelopes SET status=?, published_at=? WHERE id=? AND status=?`,
		string(model.EnvelopeActive), now, env.ID, string(model.EnvelopeDraft))
	if err != nil {
		return fmt.Errorf("activate envelope: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrConflict
	}
	return tx.Commit()
}

// Supersede 将旧生效包络降级为替代，新包络发布为生效。
// 保留作为旧版 API；内部委托给 Activate，确保降级与激活在同一事务内原子完成。
func (s *EnvelopeStore) Supersede(oldID string, newEnv *model.SafetyEnvelope) error {
	return s.Activate(newEnv)
}

func (s *EnvelopeStore) listBodies(envelopeID string) ([]model.EnvelopeBody, error) {
	rows, err := s.db.Query(`SELECT id, envelope_id, name, shape, params_json, created_at FROM envelope_bodies WHERE envelope_id=? ORDER BY created_at ASC`, envelopeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.EnvelopeBody
	for rows.Next() {
		var b model.EnvelopeBody
		var shape, paramsJSON, createdAt string
		if err := rows.Scan(&b.ID, &b.EnvelopeID, &b.Name, &shape, &paramsJSON, &createdAt); err != nil {
			return nil, err
		}
		b.Shape = model.ShapeType(shape)
		switch b.Shape {
		case model.ShapeSphere:
			b.Sphere = &model.Sphere{}
			_ = json.Unmarshal([]byte(paramsJSON), b.Sphere)
		case model.ShapeCylinder:
			b.Cylinder = &model.Cylinder{}
			_ = json.Unmarshal([]byte(paramsJSON), b.Cylinder)
		case model.ShapeBox:
			b.Box = &model.Box{}
			_ = json.Unmarshal([]byte(paramsJSON), b.Box)
		case model.ShapePlane:
			b.Plane = &model.Plane{}
			_ = json.Unmarshal([]byte(paramsJSON), b.Plane)
		}
		b.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
		out = append(out, b)
	}
	return out, rows.Err()
}

func insertBodyTx(ex interface {
	Exec(query string, args ...any) (sql.Result, error)
}, b *model.EnvelopeBody) error {
	var params any
	switch b.Shape {
	case model.ShapeSphere:
		params = b.Sphere
	case model.ShapeCylinder:
		params = b.Cylinder
	case model.ShapeBox:
		params = b.Box
	case model.ShapePlane:
		params = b.Plane
	}
	pj, _ := json.Marshal(params)
	_, err := ex.Exec(`INSERT INTO envelope_bodies (id, envelope_id, name, shape, params_json, created_at) VALUES (?,?,?,?,?,?)`,
		b.ID, b.EnvelopeID, b.Name, string(b.Shape), string(pj), b.CreatedAt.Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("insert envelope body: %w", err)
	}
	return nil
}

func fmtTimePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Format(time.RFC3339Nano)
}
