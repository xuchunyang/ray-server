package server

import (
	"fmt"
	"net/http"

	"ray-server/internal/handler"
	"ray-server/internal/store"

	"io/fs"
)

// Server Ray 调试服务器
type Server struct {
	port    int
	handler *handler.Handler
	webFS   fs.FS
}

// New 创建 Server
func New(port int, webFS fs.FS) *Server {
	s := store.Global()
	h := handler.New(s)
	return &Server{
		port:    port,
		handler: h,
		webFS:   webFS,
	}
}

// Start 启动服务器
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Ray 协议端点
	mux.HandleFunc("/", s.rootHandler)

	// API 端点
	mux.HandleFunc("/api/entries", s.handler.HandleGetEntries)
	mux.HandleFunc("/api/screens", s.handler.HandleGetScreens)
	mux.HandleFunc("/api/clear", s.handler.HandleClear)

	// 静态文件服务（Web UI）
	fileServer := http.FileServer(http.FS(s.webFS))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	addr := fmt.Sprintf(":%d", s.port)
	fmt.Printf("🚀 Ray Server started on http://localhost:%d\n", s.port)
	fmt.Printf("📡 Listening for Ray payloads on POST http://localhost:%d/\n", s.port)
	fmt.Printf("🌐 Web UI available at http://localhost:%d/\n", s.port)
	fmt.Println("Press Ctrl+C to stop")

	return http.ListenAndServe(addr, mux)
}

// rootHandler 处理根路径：GET 返回 Web UI，POST 接收 Ray payload
func (s *Server) rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.handler.HandlePost(w, r)
		return
	}
	// GET 请求返回 Web UI
	http.FileServer(http.FS(s.webFS)).ServeHTTP(w, r)
}
