package store

import (
	"ray-server/internal/model"
	"sync"
)

// Store 内存存储，管理所有调试记录
type Store struct {
	mu      sync.RWMutex
	entries []model.StoredEntry
	screen  string // 当前 screen
}

// New 创建一个新的 Store
func New() *Store {
	return &Store{
		entries: make([]model.StoredEntry, 0),
		screen:  "default",
	}
}

var globalStore = New()

// Global 返回全局 Store 实例
func Global() *Store {
	return globalStore
}

// Add 添加一条或多条记录
func (s *Store) Add(entries ...model.StoredEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, e := range entries {
		// 如果 payload type 是 screen，更新当前 screen
		if e.Payload.Type == "screen" {
			if content, ok := e.Payload.Content.(map[string]any); ok {
				if name, ok := content["name"].(string); ok {
					s.screen = name
				}
			}
			e.Screen = s.screen
		} else {
			e.Screen = s.screen
		}
		s.entries = append(s.entries, e)
	}
}

// Clear 清空所有记录
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = make([]model.StoredEntry, 0)
}

// GetEntries 获取所有记录（按 screen 过滤，空字符串表示全部）
func (s *Store) GetEntries(screen string) []model.StoredEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if screen == "" {
		result := make([]model.StoredEntry, len(s.entries))
		copy(result, s.entries)
		return result
	}

	result := make([]model.StoredEntry, 0)
	for _, e := range s.entries {
		if e.Screen == screen {
			result = append(result, e)
		}
	}
	return result
}

// GetScreens 获取所有存在的 screen 名称列表
func (s *Store) GetScreens() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, e := range s.entries {
		if !seen[e.Screen] {
			seen[e.Screen] = true
			result = append(result, e.Screen)
		}
	}
	return result
}

// Count 返回记录总数
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.entries)
}
