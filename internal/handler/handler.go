package handler

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"ray-server/internal/model"
	"ray-server/internal/store"
)

// Handler HTTP 请求处理器
type Handler struct {
	store *store.Store
}

// New 创建 Handler
func New(s *store.Store) *Handler {
	return &Handler{store: s}
}

// HandlePost 处理 POST / 请求 - 接收 Ray payload
func (h *Handler) HandlePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.RayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "Invalid JSON payload",
		})
		return
	}

	// 将 payload 转为存储格式
	entries := make([]model.StoredEntry, 0, len(req.Payloads))
	for _, p := range req.Payloads {
		entry := model.StoredEntry{
			ID:        newUUID(),
			UUID:      req.UUID,
			Payload:   p,
			Meta:      req.Meta,
			Timestamp: time.Now(),
		}

		// 处理 clear 类型
		if p.Type == "clear" {
			h.store.Clear()
			entries = make([]model.StoredEntry, 0)
			continue
		}

		entries = append(entries, entry)
	}

	if len(entries) > 0 {
		h.store.Add(entries...)
	}

	log.Printf("[Ray] Received %d payload(s), uuid=%s", len(req.Payloads), req.UUID)

	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
	})
}

// HandleGetEntries 处理 GET /api/entries - 返回所有记录
func (h *Handler) HandleGetEntries(w http.ResponseWriter, r *http.Request) {
	screen := r.URL.Query().Get("screen")
	entries := h.store.GetEntries(screen)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"entries": entries,
		"count":   len(entries),
	})
}

// HandleGetScreens 处理 GET /api/screens - 返回所有 screen
func (h *Handler) HandleGetScreens(w http.ResponseWriter, r *http.Request) {
	screens := h.store.GetScreens()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"screens":  screens,
		"current":  "",
	})
}

// HandleClear 处理 POST /api/clear - 清空记录
func (h *Handler) HandleClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	h.store.Clear()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
	})
}

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		fmt.Fprintf(w, `{"ok":false,"error":"encode failed"}`)
	}
}
