package httpapi

import (
	"net/http"

	"task202-forceenv/internal/evidence"
	"task202-forceenv/internal/model"
	"task202-forceenv/internal/trajectory"
)

// trajectoryCreatePayload 创建轨迹请求体。
type trajectoryCreatePayload struct {
	RobotID string `json:"robot_id"`
	Name    string `json:"name"`
	DOF     int    `json:"dof"`
	Digest  string `json:"digest"`
}

// pointsPayload 追加轨迹点请求体。
type pointsPayload struct {
	Points []model.TrajectoryPoint `json:"points"`
}

// samplesPayload 追加力采样请求体。
type samplesPayload struct {
	Samples []model.ForceSample `json:"samples"`
}

func (s *Server) handleTrajectoryCreate(w http.ResponseWriter, r *http.Request) {
	var p trajectoryCreatePayload
	if err := decodeJSON(r, &p); err != nil {
		writeErr(w, err)
		return
	}
	// 允许客户端省略摘要：由服务端按点+采样内容计算
	if p.Digest == "" {
		// 此时只登记空轨迹，摘要由后续上传计算后回填
		// 这里简化：无摘要时先创建，finalize 时再统一计算摘要
	}
	t, err := s.app.Trajectories.Create(p.RobotID, p.Name, p.Digest, p.DOF)
	if err != nil {
		writeErr(w, err)
		return
	}
	created(w, t)
}

func (s *Server) handleTrajectoryList(w http.ResponseWriter, r *http.Request) {
	robotID := r.URL.Query().Get("robot_id")
	ts, err := s.app.Trajectories.List(robotID)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, ts)
}

func (s *Server) handleTrajectoryGet(w http.ResponseWriter, r *http.Request) {
	t, err := s.app.Trajectories.Get(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, t)
}

func (s *Server) handleTrajectoryAddPoints(w http.ResponseWriter, r *http.Request) {
	var p pointsPayload
	if err := decodeJSON(r, &p); err != nil {
		writeErr(w, err)
		return
	}
	t, err := s.app.Trajectories.AddPoints(pathID(r, "id"), p.Points)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, t)
}

func (s *Server) handleTrajectoryAddSamples(w http.ResponseWriter, r *http.Request) {
	var p samplesPayload
	if err := decodeJSON(r, &p); err != nil {
		writeErr(w, err)
		return
	}
	t, err := s.app.Trajectories.AddSamples(pathID(r, "id"), p.Samples)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, t)
}

func (s *Server) handleTrajectoryFinalize(w http.ResponseWriter, r *http.Request) {
	t, err := s.app.Trajectories.Finalize(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, t)
}

func (s *Server) handleTrajectorySegments(w http.ResponseWriter, r *http.Request) {
	segs, err := s.app.Trajectories.Segments(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, segs)
}

func (s *Server) handleTrajectoryInterpolate(w http.ResponseWriter, r *http.Request) {
	gap := 0.5
	if g := r.URL.Query().Get("gap_threshold"); g != "" {
		if _, err := fmtSscanFloat(g, &gap); err != nil {
			writeErr(w, model.ErrInvalidArgument)
			return
		}
	}
	res, err := s.app.Trajectories.Interpolate(pathID(r, "id"), gap)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, res)
}

func (s *Server) handleTrajectoryValidate(w http.ResponseWriter, r *http.Request) {
	step := 0.02
	if st := r.URL.Query().Get("step"); st != "" {
		if _, err := fmtSscanFloat(st, &step); err != nil {
			writeErr(w, model.ErrInvalidArgument)
			return
		}
	}
	run, err := s.app.Validations.Validate(pathID(r, "id"), step)
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, run)
}

func (s *Server) handleTrajectoryArchive(w http.ResponseWriter, r *http.Request) {
	t, err := s.app.Trajectories.Archive(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ok(w, t)
}

func (s *Server) handleTrajectoryFirstViolation(w http.ResponseWriter, r *http.Request) {
	fv, run, err := s.app.Validations.FirstViolation(pathID(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	vs, err := s.app.Validations.Violations(run.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	report := evidence.BuildReport(run, vs)
	ok(w, map[string]any{
		"run_id":           run.ID,
		"run_result":       run.Result,
		"envelope_id":      run.EnvelopeID,
		"envelope_version": run.EnvelopeVersion,
		"robot_version":    run.RobotVersion,
		"first_violation":  fv,
		"report":           report.Markdown(),
	})
}

// RecomputeDigest 由轨迹内容计算摘要（供客户端调用），内部服务。
var _ = trajectory.Digest

func fmtSscanFloat(s string, dst *float64) (int, error) {
	var v float64
	var n int
	var err error
	// 简易解析（避免 strconv 歧义）
	p := s
	neg := false
	if len(p) > 0 && p[0] == '-' {
		neg = true
		p = p[1:]
	}
	frac := 1.0
	dot := false
	for _, c := range p {
		if c == '.' && !dot {
			dot = true
			continue
		}
		if c < '0' || c > '9' {
			return 0, model.ErrInvalidArgument
		}
		if dot {
			frac *= 0.1
			v += float64(c-'0') * frac
		} else {
			v = v*10 + float64(c-'0')
		}
		n++
	}
	if neg {
		v = -v
	}
	*dst = v
	return n, err
}
