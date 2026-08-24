package httpapi

import (
	"net/http"

	"task202-forceenv/internal/model"
)

// robotPayload 机器人创建/更新请求体。
type robotPayload struct {
	Name         string            `json:"name"`
	DOF          int               `json:"dof"`
	JointLimits  []model.JointLimit `json:"joint_limits"`
	MaxSpeed     float64           `json:"max_joint_speed"`
	MaxForceZ    float64           `json:"max_force_z"`
	EstopWindow  float64           `json:"estop_window_sec"`
	LinkLengths  []float64         `json:"link_lengths"`
	ToolOffset   model.Vec3        `json:"tool_offset"`
}

func (s *Server) handleRobotCreate(w http.ResponseWriter, r *http.Request) {
	var p robotPayload
	if err := decodeJSON(r, &p); err != nil {
		writeErr(w, err)
		return
	}
	robot, err := s.app.Robots.Create(p.Name, p.DOF, p.JointLimits, p.MaxSpeed, p.MaxForceZ, p.EstopWindow, p.LinkLengths, p.ToolOffset)
	if err != nil {
		writeErr(w, err)
		return
	}
	created(w, robot)
}

func (s *Server) handleRobotList(w http.ResponseWriter, r *http.Request) {
	var status *model.RobotStatus
	if st := r.URL.Query().Get("status"); st != "" {
		s := model.RobotStatus(st)
		status = &s
	}
	robots, err := s.app.Robots.List(status)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, robots)
}

func (s *Server) handleRobotGet(w http.ResponseWriter, r *http.Request) {
	robot, err := s.app.Robots.Get(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, robot)
}

func (s *Server) handleRobotUpdate(w http.ResponseWriter, r *http.Request) {
	var p robotPayload
	if err := decodeJSON(r, &p); err != nil {
		writeErr(w, err)
		return
	}
	robot, err := s.app.Robots.Update(pathID(r, "id"), p.Name, p.JointLimits, p.MaxSpeed, p.MaxForceZ, p.EstopWindow, p.LinkLengths, p.ToolOffset)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, robot)
}

func (s *Server) handleRobotActivate(w http.ResponseWriter, r *http.Request) {
	robot, err := s.app.Robots.Activate(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, robot)
}

func (s *Server) handleRobotRetire(w http.ResponseWriter, r *http.Request) {
	robot, err := s.app.Robots.Retire(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, robot)
}

// handleRobotLimits 返回机器人当前动力学限位快照（验证引擎使用的参数）。
func (s *Server) handleRobotLimits(w http.ResponseWriter, r *http.Request) {
	robot, err := s.app.Robots.Get(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, map[string]any{
		"robot_id":          robot.ID,
		"version":           robot.Version,
		"joint_limits":      robot.JointLimits,
		"max_joint_speed":   robot.MaxJointSpeed,
		"max_force_z":       robot.MaxForceZ,
		"estop_window_sec":  robot.EstopWindowSec,
		"link_lengths":      robot.LinkLengths,
		"tool_offset":       robot.ToolOffset,
		"status":            robot.Status,
	})
}
