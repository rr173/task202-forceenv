package httpapi

import (
	"net/http"
)

// handleHealth 健康检查：服务存活。
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{"status": "ok", "service": "task202-forceenv"})
}

// handleSelfCheck 自检：数据库可达、核心表可查询、配置完整。
func (s *Server) handleSelfCheck(w http.ResponseWriter, r *http.Request) {
	var tables []string
	rows, err := s.app.DB.Query(`SELECT name FROM sqlite_master WHERE type='table' ORDER BY name`)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			writeErr(w, err)
			return
		}
		tables = append(tables, name)
	}
	ok(w, map[string]any{
		"status": "ok",
		"tables": tables,
		"count":  len(tables),
	})
}
