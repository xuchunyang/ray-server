package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"os"

	"ray-server/internal/server"
)

//go:embed all:web
var webFS embed.FS

func main() {
	port := flag.Int("port", 23517, "Server port (default: 23517)")
	help := flag.Bool("help", false, "Show help")
	flag.Parse()

	if *help {
		fmt.Println("Ray Server - 本地调试服务器")
		fmt.Println()
		fmt.Println("用法:")
		fmt.Println("  ray-server [options]")
		fmt.Println()
		fmt.Println("选项:")
		fmt.Println("  -port int    监听端口 (默认 23517)")
		fmt.Println("  -help        显示帮助")
		fmt.Println()
		fmt.Println("示例:")
		fmt.Println("  ray-server              # 使用默认端口 23517")
		fmt.Println("  ray-server -port 8080   # 使用端口 8080")
		os.Exit(0)
	}

	// 剥离 embed 的前缀，使路径正确
	webContent, err := fs.Sub(webFS, "web")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	srv := server.New(*port, webContent)
	if err := srv.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
