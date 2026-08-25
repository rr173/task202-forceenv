package service

import (
	"time"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/store"
)

// EnvelopeService 安全包络领域服务。
type EnvelopeService struct {
	store      *store.EnvelopeStore
	robotStore *store.RobotStore
}

// NewEnvelopeService 构造服务。
func NewEnvelopeService(st *store.EnvelopeStore, rs *store.RobotStore) *EnvelopeService {
	return &EnvelopeService{store: st, robotStore: rs}
}

// Create 创建包络草稿（绑定机器人）。
func (s *EnvelopeService) Create(robotID, name, notes string) (*model.SafetyEnvelope, error) {
	if _, err := s.robotStore.Get(robotID); err != nil {
		return nil, err
	}
	env := &model.SafetyEnvelope{
		ID:        NewID("env"),
		RobotID:   robotID,
		Name:      name,
		Version:   0, // 由 store.Create 按机器人现有版本递增分配
		Status:    model.EnvelopeDraft,
		Notes:     notes,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.store.Create(env); err != nil {
		return nil, err
	}
	return env, nil
}

// Get 读取包络。
func (s *EnvelopeService) Get(id string) (*model.SafetyEnvelope, error) { return s.store.Get(id) }

// List 列出包络。
func (s *EnvelopeService) List(robotID string, status *model.EnvelopeStatus) ([]model.SafetyEnvelope, error) {
	return s.store.List(robotID, status)
}

// Active 返回机器人当前生效包络。
func (s *EnvelopeService) Active(robotID string) (*model.SafetyEnvelope, error) {
	return s.store.Active(robotID)
}

// AddBody 向草稿包络添加禁入体。
func (s *EnvelopeService) AddBody(envelopeID, name string, shape model.ShapeType, sphere *model.Sphere, cyl *model.Cylinder, box *model.Box, plane *model.Plane) (*model.EnvelopeBody, error) {
	env, err := s.store.Get(envelopeID)
	if err != nil {
		return nil, err
	}
	b := &model.EnvelopeBody{
		ID:         NewID("body"),
		EnvelopeID: envelopeID,
		Name:       name,
		Shape:      shape,
		Sphere:     sphere,
		Cylinder:   cyl,
		Box:        box,
		Plane:      plane,
		CreatedAt:  time.Now().UTC(),
	}
	if err := s.store.AddBody(env, b); err != nil {
		return nil, err
	}
	return b, nil
}

// DeleteBody 从草稿包络删除禁入体。
func (s *EnvelopeService) DeleteBody(envelopeID, bodyID string) error {
	env, err := s.store.Get(envelopeID)
	if err != nil {
		return err
	}
	return s.store.DeleteBody(env, bodyID)
}

// Publish 发布包络：旧生效包络降级为替代，新包络成为生效。
// 已发布的包络不可直接修改（必须新建草稿再发布新版本）。
func (s *EnvelopeService) Publish(envelopeID string) (*model.SafetyEnvelope, error) {
	env, err := s.store.Get(envelopeID)
	if err != nil {
		return nil, err
	}
	if env.Status == model.EnvelopeActive {
		return env, nil
	}
	if env.Status != model.EnvelopeDraft {
		return nil, model.ErrInvalidState
	}
	if len(env.Bodies) == 0 {
		return nil, model.ErrInvalidArgument // 空包络不允许发布
	}
	old, err := s.store.Active(env.RobotID)
	if err != nil && err != model.ErrEnvelopeNotActive {
		return nil, err
	}
	if old != nil && old.ID == env.ID {
		return env, nil
	}
	if old != nil {
		if err := s.store.Supersede(old.ID, env); err != nil {
			return nil, err
		}
	} else {
		now := time.Now().UTC()
		env.Status = model.EnvelopeActive
		env.PublishedAt = &now
		if err := s.store.Update(env, env.Version); err != nil {
			return nil, err
		}
	}
	// 重新读取以返回一致状态
	return s.store.Get(env.ID)
}
