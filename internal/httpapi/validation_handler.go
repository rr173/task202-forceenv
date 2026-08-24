package httpapi

import (
	"net/http"
	"strconv"
)

// handleValidationGet 查询验证运行状态与结论。
func (s *Server) handleValidationGet(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(pathID(r, "runId"))
	if err != nil {
		writeErr(w, err)
		return
	}
	run, err := s.app.Validations.GetRun(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, run)
}

// handleValidationViolations 查询一次运行的违规证据列表。
func (s *Server) handleValidationViolations(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(pathID(r, "runId"))
	if err != nil {
		writeErr(w, err)
		return
	}
	vs, err := s.app.Validations.Violations(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, vs)
}
