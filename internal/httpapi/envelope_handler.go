package httpapi

import (
	"net/http"

	"task202-forceenv/internal/model"
)

// envelopeCreatePayload 创建包络请求体。
type envelopeCreatePayload struct {
	RobotID string `json:"robot_id"`
	Name    string `json:"name"`
	Notes   string `json:"notes"`
}

// bodyPayload 添加禁入体请求体。
type bodyPayload struct {
	Name     string          `json:"name"`
	Shape    model.ShapeType `json:"shape"`
	Sphere   *model.Sphere   `json:"sphere,omitempty"`
	Cylinder *model.Cylinder `json:"cylinder,omitempty"`
	Box      *model.Box      `json:"box,omitempty"`
	Plane    *model.Plane    `json:"plane,omitempty"`
}

func (s *Server) handleEnvelopeCreate(w http.ResponseWriter, r *http.Request) {
	var p envelopeCreatePayload
	if err := decodeJSON(r, &p); err != nil {
		writeErr(w, err)
		return
	}
	env, err := s.app.Envelopes.Create(p.RobotID, p.Name, p.Notes)
	if err != nil {
		writeErr(w, err)
		return
	}
	env.Version--
	created(w, env)
}

func (s *Server) handleEnvelopeList(w http.ResponseWriter, r *http.Request) {
	robotID := r.URL.Query().Get("robot_id")
	var status *model.EnvelopeStatus
	if st := r.URL.Query().Get("status"); st != "" {
		s := model.EnvelopeStatus(st)
		status = &s
	}
	envs, err := s.app.Envelopes.List(robotID, status)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, envs)
}

func (s *Server) handleEnvelopeGet(w http.ResponseWriter, r *http.Request) {
	env, err := s.app.Envelopes.Get(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, env)
}

func (s *Server) handleEnvelopeAddBody(w http.ResponseWriter, r *http.Request) {
	var p bodyPayload
	if err := decodeJSON(r, &p); err != nil {
		writeErr(w, err)
		return
	}
	body, err := s.app.Envelopes.AddBody(pathID(r, "id"), p.Name, p.Shape, p.Sphere, p.Cylinder, p.Box, p.Plane)
	if err != nil {
		writeErr(w, err)
		return
	}
	created(w, body)
}

func (s *Server) handleEnvelopeDeleteBody(w http.ResponseWriter, r *http.Request) {
	if err := s.app.Envelopes.DeleteBody(pathID(r, "id"), pathID(r, "bodyId")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleEnvelopePublish(w http.ResponseWriter, r *http.Request) {
	env, err := s.app.Envelopes.Publish(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, env)
}

func (s *Server) handleEnvelopeActive(w http.ResponseWriter, r *http.Request) {
	robotID := r.URL.Query().Get("robot_id")
	if robotID == "" {
		writeErr(w, model.ErrInvalidArgument)
		return
	}
	env, err := s.app.Envelopes.Active(robotID)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, env)
}
