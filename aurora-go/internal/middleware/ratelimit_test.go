package middleware

import (
	"testing"
	"time"
)

func TestGetRateLimitConfig_NewRulesAndLongestPrefix(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		wantLimit int
		wantWin   time.Duration
	}{
		{"登录 5/min", "/api/users/login", 5, time.Minute},
		{"验证码 1/min", "/api/users/code", 1, time.Minute},
		{"文章密码校验 5/min", "/api/articles/access", 5, time.Minute},
		{"重置密码 5/min", "/api/users/password", 5, time.Minute},
		{"访客上报 30/min", "/api/report", 30, time.Minute},
		{"评论子路径命中前缀 10/min", "/api/comments/save", 10, time.Minute},
		{"后台 60/s", "/api/admin/articles", 60, time.Second},
		{"搜索 20/s", "/api/articles/search", 20, time.Second},
		{"其他默认 100/s", "/api/articles/all", 100, time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := getRateLimitConfig(tt.path)
			if cfg.RequestsPerSecond != tt.wantLimit || cfg.Window != tt.wantWin {
				t.Errorf("getRateLimitConfig(%q) = %d/%v; want %d/%v", tt.path, cfg.RequestsPerSecond, cfg.Window, tt.wantLimit, tt.wantWin)
			}
		})
	}
}
