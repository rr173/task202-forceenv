// Package service 编排仓储与安全引擎，暴露领域服务给 HTTP 层与 smoke-test。
package service

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"sync"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/store"
)

// App 聚合所有服务依赖，并提供 ID 生成与并发控制。
type App struct {
	DB *sql.DB

	Robots     *RobotService
	Envelopes  *EnvelopeService
	Trajectories *TrajectoryService
	Validations *ValidationService

	runMu sync.Mutex // 保护验证运行的串行化检查（同轨迹单任务）
}

// NewApp 装配应用：打开数据库、构造各仓储与服务。
func NewApp(dsn string) (*App, error) {
	db, err := store.Open(dsn)
	if err != nil {
		return nil, err
	}
	app := &App{DB: db}
	robotStore := store.NewRobotStore(db)
	envStore := store.NewEnvelopeStore(db)
	trajStore := store.NewTrajectoryStore(db)
	valStore := store.NewValidationStore(db)

	app.Robots = NewRobotService(robotStore)
	app.Envelopes = NewEnvelopeService(envStore, robotStore)
	app.Trajectories = NewTrajectoryService(trajStore, robotStore)
	app.Validations = NewValidationService(valStore, trajStore, envStore, robotStore, app)
	return app, nil
}

// Close 关闭数据库连接。
func (a *App) Close() error { return a.DB.Close() }

// NewID 生成随机十六进制 ID。
func NewID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return prefix + "-" + hex.EncodeToString(b)
}

// LockRuns 获取验证串行化锁（供 ValidationService 使用）。
func (a *App) LockRuns()   { a.runMu.Lock() }
func (a *App) UnlockRuns() { a.runMu.Unlock() }

// ensure 领域状态校验辅助。
func ensure(cond bool, err error) error {
	if !cond {
		return err
	}
	return nil
}

var _ = model.ErrNotFound
