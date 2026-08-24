package service

import (
	"time"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/store"
)

// RobotService 机器人配置领域服务。
type RobotService struct {
	store *store.RobotStore
}

// NewRobotService 构造服务。
func NewRobotService(st *store.RobotStore) *RobotService { return &RobotService{store: st} }

// Create 创建草稿机器人。
func (s *RobotService) Create(name string, dof int, limits []model.JointLimit, maxSpeed, maxForce, estop float64, links []float64, tool model.Vec3) (*model.RobotConfig, error) {
	r, err := model.NewRobotConfig(name, dof, limits, maxSpeed, maxForce, estop, links, tool)
	if err != nil {
		return nil, err
	}
	r.ID = NewID("robot")
	if err := s.store.Create(r); err != nil {
		return nil, err
	}
	return r, nil
}

// Get 读取机器人。
func (s *RobotService) Get(id string) (*model.RobotConfig, error) { return s.store.Get(id) }

// List 列出机器人。
func (s *RobotService) List(status *model.RobotStatus) ([]model.RobotConfig, error) {
	return s.store.List(status)
}

// Update 更新草稿机器人；激活/停用状态不可直接编辑。
func (s *RobotService) Update(id, name string, limits []model.JointLimit, maxSpeed, maxForce, estop float64, links []float64, tool model.Vec3) (*model.RobotConfig, error) {
	r, err := s.store.Get(id)
	if err != nil {
		return nil, err
	}
	if r.Status != model.RobotDraft {
		return nil, model.ErrPublishedModify
	}
	r.Name = name
	r.JointLimits = limits
	r.MaxJointSpeed = maxSpeed
	r.MaxForceZ = maxForce
	r.EstopWindowSec = estop
	r.LinkLengths = links
	r.ToolOffset = tool
	if err := r.Validate(); err != nil {
		return nil, err
	}
	r.UpdatedAt = time.Now().UTC()
	if err := s.store.Update(r, r.Version); err != nil {
		return nil, err
	}
	return r, nil
}

// Activate 激活机器人（版本 +1，锁定几何与动力学参数）。
func (s *RobotService) Activate(id string) (*model.RobotConfig, error) {
	r, err := s.store.Get(id)
	if err != nil {
		return nil, err
	}
	if r.Status == model.RobotActive {
		return r, nil // 幂等
	}
	if r.Status == model.RobotRetired {
		return nil, model.ErrInvalidState
	}
	r.Status = model.RobotActive
	r.Version++
	r.UpdatedAt = time.Now().UTC()
	if err := s.store.Update(r, r.Version-1); err != nil {
		return nil, err
	}
	return r, nil
}

// Retire 停用机器人（不可再参与验证）。
func (s *RobotService) Retire(id string) (*model.RobotConfig, error) {
	r, err := s.store.Get(id)
	if err != nil {
		return nil, err
	}
	if r.Status == model.RobotRetired {
		return r, nil
	}
	r.Status = model.RobotRetired
	r.Version++
	r.UpdatedAt = time.Now().UTC()
	if err := s.store.Update(r, r.Version-1); err != nil {
		return nil, err
	}
	return r, nil
}
