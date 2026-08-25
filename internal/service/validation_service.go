package service

import (
	"fmt"
	"time"

	"task202-forceenv/internal/geometry"
	"task202-forceenv/internal/model"
	"task202-forceenv/internal/safety"
	"task202-forceenv/internal/store"
	"task202-forceenv/internal/trajectory"
)

// ValidationService 验证编排：锁定运行、装配引擎、执行并落库证据。
type ValidationService struct {
	valStore   *store.ValidationStore
	trajStore  *store.TrajectoryStore
	envStore   *store.EnvelopeStore
	robotStore *store.RobotStore
	app        *App
}

// NewValidationService 构造服务。
func NewValidationService(vs *store.ValidationStore, ts *store.TrajectoryStore, es *store.EnvelopeStore, rs *store.RobotStore, app *App) *ValidationService {
	return &ValidationService{valStore: vs, trajStore: ts, envStore: es, robotStore: rs, app: app}
}

// Validate 触发一次验证：
//  1. 轨迹必须为待验证；2. 机器人必须激活；3. 必须存在生效包络；
//  4. 同一轨迹无 running 任务；5. 缺口不可判定时返回 inconclusive。
func (s *ValidationService) Validate(trajID string, step float64) (*model.ValidationRun, error) {
	t, err := s.trajStore.Get(trajID)
	if err != nil {
		return nil, err
	}
	// 待验证可首次验证；违规后可替换包络重跑；通过/封存后不允许（需派生新版本）
	if t.Status != model.TrajectoryPending && t.Status != model.TrajectoryViolated {
		return nil, model.ErrTrajectoryNotReady
	}
	robot, err := s.robotStore.Get(t.RobotID)
	if err != nil {
		return nil, err
	}
	if robot.Status != model.RobotActive {
		return nil, model.ErrRobotInactive
	}
	env, err := s.envStore.Active(t.RobotID)
	if err != nil {
		return nil, err
	}
	// 生效快照的所有禁入体必须稳定用于碰撞检查，不可丢弃任何一项。
	if len(env.Bodies) == 0 {
		return nil, model.ErrInvalidArgument
	}
	if step <= 0 {
		step = 0.02 // 默认 20ms 网格
	}

	// 串行化：同轨迹只运行一个任务
	s.app.LockRuns()
	defer s.app.UnlockRuns()
	if _, err := s.valStore.RunningRun(trajID); err == nil {
		return nil, model.ErrValidationRunning
	}

	run := &model.ValidationRun{
		TrajectoryID:    trajID,
		EnvelopeID:      env.ID,
		EnvelopeVersion: env.Version,
		RobotVersion:    robot.Version,
		Status:          model.ValidationRunning,
		Result:          model.ResultInconclusive,
		StartedAt:       time.Now().UTC(),
	}
	if err := s.valStore.CreateRun(run); err != nil {
		return nil, err
	}
	// 读取自增 ID
	latest, err := s.runsLatest(trajID)
	if err != nil {
		return nil, err
	}
	run.ID = latest.ID

	// 装配数据
	points, err := s.trajStore.Points(trajID)
	if err != nil {
		s.failRun(run, err)
		return nil, err
	}
	samples, err := s.trajStore.Samples(trajID)
	if err != nil {
		s.failRun(run, err)
		return nil, err
	}
	segs, err := s.trajStore.Segments(trajID)
	if err != nil {
		s.failRun(run, err)
		return nil, err
	}

	// 装配引擎
	kin := geometry.NewKinematics(robot.LinkLengths, robot.ToolOffset)
	toolRadius := kin.ToolRadius()
	chk := safety.NewChecker(robot)
	col := safety.NewCollisionDetector(kin, toolRadius, env.Bodies)
	engine := safety.NewEngine(chk, col, step)

	result, violations := engine.Run(points, samples, segs)
	now := time.Now().UTC()
	run.Status = model.ValidationCompleted
	run.Result = result
	run.ViolationCount = len(violations)
	run.FinishedAt = &now
	if fv := safety.FirstViolation(violations); fv != nil {
		run.FirstViolationT = &fv.T
	}
	if err := s.valStore.FinishRun(run); err != nil {
		return nil, err
	}
	if len(violations) > 0 {
		if err := s.valStore.AddViolations(run.ID, violations); err != nil {
			return nil, err
		}
	}
	// 同步轨迹状态
	switch result {
	case model.ResultPassed:
		t.Status = model.TrajectoryPassed
	case model.ResultViolated:
		t.Status = model.TrajectoryViolated
	}
	t.UpdatedAt = now
	_ = s.trajStore.UpdateStatus(t)
	return run, nil
}

// GetRun 读取验证运行。
func (s *ValidationService) GetRun(id int) (*model.ValidationRun, error) {
	return s.valStore.GetRun(id)
}

// Violations 读取运行违规。
func (s *ValidationService) Violations(runID int) ([]model.Violation, error) {
	return s.valStore.Violations(runID)
}

// FirstViolation 返回轨迹最新运行的首个违规证据。
func (s *ValidationService) FirstViolation(trajID string) (*model.Violation, *model.ValidationRun, error) {
	runs, err := s.valStore.RunsByTrajectory(trajID)
	if err != nil {
		return nil, nil, err
	}
	for i := range runs {
		if runs[i].ViolationCount > 0 {
			vs, err := s.valStore.Violations(runs[i].ID)
			if err != nil {
				return nil, nil, err
			}
			fv := safety.FirstViolation(vs)
			if fv == nil {
				continue
			}
			return fv, &runs[i], nil
		}
	}
	return nil, nil, model.ErrNotFound
}

func (s *ValidationService) runsLatest(trajID string) (*model.ValidationRun, error) {
	runs, err := s.valStore.RunsByTrajectory(trajID)
	if err != nil {
		return nil, err
	}
	if len(runs) == 0 {
		return nil, model.ErrNotFound
	}
	return &runs[0], nil
}

func (s *ValidationService) failRun(run *model.ValidationRun, err error) {
	now := time.Now().UTC()
	run.Status = model.ValidationFailed
	run.Result = model.ResultInconclusive
	run.ErrorMessage = fmt.Sprintf("%v", err)
	run.FinishedAt = &now
	_ = s.valStore.FinishRun(run)
}

func fmtmax(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

var _ = trajectory.NewAligner
