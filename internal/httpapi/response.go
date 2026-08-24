package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// decodeJSON 解析请求体并限制大小（1MB）。
func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, v); err != nil {
		return err
	}
	return nil
}

// pathID 从路由路径取 ID 参数。
func pathID(r *http.Request, key string) string {
	return r.PathValue(key)
}

// ok 200 响应。
func ok(w http.ResponseWriter, v any) { writeJSON(w, http.StatusOK, v) }

// created 201 响应。
func created(w http.ResponseWriter, v any) { writeJSON(w, http.StatusCreated, v) }
