package service

import (
	"sync"
	"time"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/store"
)

// EnvelopeService 安全包络领域服务。
type EnvelopeService struct {
	store      *store.EnvelopeStore
	robotStore *store.RobotStore

	publishMu sync.Map // map[robotID]*sync.Mutex，按机器人串行化发布
}

// NewEnvelopeService 构造服务。
func NewEnvelopeService(st *store.EnvelopeStore, rs *store.RobotStore) *EnvelopeService {
	return &EnvelopeService{store: st, robotStore: rs}
}

// publishLock 返回（必要时创建）某机器人专用的发布互斥锁。
// 发布是 read-then-write 的临界区：必须串行化"读取当前 active → 降级 → 激活候选"
// 整段决策，否则并发发布会各自看到旧 active 并都把自己置为 active，产生多个生效包络。
func (s *EnvelopeService) publishLock(robotID string) *sync.Mutex {
	v, _ := s.publishMu.LoadOrStore(robotID, &sync.Mutex{})
	return v.(*sync.Mutex)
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
		Version:   1,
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
//
// 并发安全：同一机器人的发布按 robotID 串行化（publishLock），并在单个数据库事务内
// 原子完成"降级所有现存 active → 激活候选草稿"。即便 20 个候选并发发布，
// 每个请求持锁后顺序执行：先到的候选先成为 active，后续候选发布时把前者降级为
// superseded 再激活自身，最终仅留下最后一个发布者为 active，其余全部 superseded，
// 所有请求均稳定返回各自发布后的状态。
func (s *EnvelopeService) Publish(envelopeID string) (*model.SafetyEnvelope, error) {
	env, err := s.store.Get(envelopeID)
	if err != nil {
		return nil, err
	}
	if len(env.Bodies) == 0 {
		return nil, model.ErrInvalidArgument // 空包络不允许发布
	}

	// 同机器人发布互斥：保证"读取当前状态 → 降级 → 激活"整段不可与并发发布交错
	mu := s.publishLock(env.RobotID)
	mu.Lock()
	defer mu.Unlock()

	// 持锁后重新读取最新状态，避免并发间被其他发布改写
	env, err = s.store.Get(envelopeID)
	if err != nil {
		return nil, err
	}
	switch env.Status {
	case model.EnvelopeActive:
		// 幂等：已经是当前生效包络，直接返回
		return env, nil
	case model.EnvelopeSuperseded:
		// 已被更晚的发布取代，不可复活
		return nil, model.ErrInvalidState
	}
	// draft：执行原子发布（事务内降级所有 active + 激活本候选）
	if err := s.store.Activate(env); err != nil {
		return nil, err
	}
	// 重新读取以返回一致状态
	return s.store.Get(env.ID)
}
