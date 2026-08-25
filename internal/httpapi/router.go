// Package httpapi 提供 HTTP 接口层：路由、中间件、JSON 响应与错误映射。
package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"task202-forceenv/internal/model"
	"task202-forceenv/internal/service"
)

// Server HTTP 服务器。
type Server struct {
	app *service.App
	mux *http.ServeMux
}

// New 构造服务器并注册全部路由。
func New(app *service.App) *Server {
	s := &Server{app: app, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler 返回可被 http.Server 使用的处理器。
func (s *Server) Handler() http.Handler { return s.mux }

// routes 注册 API 路由。所有能力统一以 /api 前缀。
func (s *Server) routes() {
	// 健康与自检
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/selfcheck", s.handleSelfCheck)

	// 机器人配置
	s.mux.HandleFunc("POST /api/robots", s.handleRobotCreate)
	s.mux.HandleFunc("GET /api/robots", s.handleRobotList)
	s.mux.HandleFunc("GET /api/robots/{id}", s.handleRobotGet)
	s.mux.HandleFunc("PUT /api/robots/{id}", s.handleRobotUpdate)
	s.mux.HandleFunc("POST /api/robots/{id}/activate", s.handleRobotActivate)
	s.mux.HandleFunc("POST /api/robots/{id}/retire", s.handleRobotRetire)
	s.mux.HandleFunc("GET /api/robots/{id}/limits", s.handleRobotLimits)

	// 安全包络
	s.mux.HandleFunc("POST /api/envelopes", s.handleEnvelopeCreate)
	s.mux.HandleFunc("GET /api/envelopes", s.handleEnvelopeList)
	s.mux.HandleFunc("GET /api/envelopes/{id}", s.handleEnvelopeGet)
	s.mux.HandleFunc("POST /api/envelopes/{id}/bodies", s.handleEnvelopeAddBody)
	s.mux.HandleFunc("DELETE /api/envelopes/{id}/bodies/{bodyId}", s.handleEnvelopeDeleteBody)
	s.mux.HandleFunc("POST /api/envelopes/{id}/publish", s.handleEnvelopePublish)
	s.mux.HandleFunc("GET /api/envelopes/active", s.handleEnvelopeActive)

	// 轨迹
	s.mux.HandleFunc("POST /api/trajectories", s.handleTrajectoryCreate)
	s.mux.HandleFunc("GET /api/trajectories", s.handleTrajectoryList)
	s.mux.HandleFunc("GET /api/trajectories/{id}", s.handleTrajectoryGet)
	s.mux.HandleFunc("POST /api/trajectories/{id}/points", s.handleTrajectoryAddPoints)
	s.mux.HandleFunc("POST /api/trajectories/{id}/samples", s.handleTrajectoryAddSamples)
	s.mux.HandleFunc("POST /api/trajectories/{id}/finalize", s.handleTrajectoryFinalize)
	s.mux.HandleFunc("GET /api/trajectories/{id}/segments", s.handleTrajectorySegments)
	s.mux.HandleFunc("POST /api/trajectories/{id}/interpolate", s.handleTrajectoryInterpolate)
	s.mux.HandleFunc("POST /api/trajectories/{id}/validate", s.handleTrajectoryValidate)
	s.mux.HandleFunc("POST /api/trajectories/{id}/archive", s.handleTrajectoryArchive)
	s.mux.HandleFunc("GET /api/trajectories/{id}/first-violation", s.handleTrajectoryFirstViolation)

	// 验证运行与证据
	s.mux.HandleFunc("GET /api/validations/{runId}", s.handleValidationGet)
	s.mux.HandleFunc("GET /api/validations/{runId}/violations", s.handleValidationViolations)
}

// writeJSON 写 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

// writeErr 把领域错误映射为 HTTP 语义并返回 JSON 错误体。
func writeErr(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, model.ErrNotFound), errors.Is(err, model.ErrBodyNotFound), errors.Is(err, model.ErrEnvelopeNotActive):
		status = http.StatusNotFound
	case errors.Is(err, model.ErrConflict), errors.Is(err, model.ErrInvalidState),
		errors.Is(err, model.ErrValidationRunning), errors.Is(err, model.ErrDigestExists),
		errors.Is(err, model.ErrAlreadyArchived):
		status = http.StatusConflict
	case errors.Is(err, model.ErrInvalidArgument), errors.Is(err, model.ErrDofMismatch),
		errors.Is(err, model.ErrTimeRegression), errors.Is(err, model.ErrUnknownUnit),
		errors.Is(err, model.ErrEmptyTrajectory):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, model.ErrPublishedModify), errors.Is(err, model.ErrRobotInactive),
		errors.Is(err, model.ErrTrajectoryNotReady), errors.Is(err, model.ErrNotArchivable),
		errors.Is(err, model.ErrGapInconclusive):
		status = http.StatusConflict
	}
	writeJSON(w, status, map[string]any{"error": err.Error()})
}
