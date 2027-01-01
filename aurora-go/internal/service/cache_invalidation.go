package service

import (
	"context"
	"log/slog"

	"github.com/aurora-go/aurora/internal/infrastructure"
)

const (
	homeInfoCacheKey       = "home:info"
	adminDashboardCacheKey = "admin:dashboard"
)

// invalidateHomeInfoCache 清除首页聚合缓存（文章/分类/标签/说说/友链/配置等写操作后调用）
func invalidateHomeInfoCache(ctx context.Context) {
	rdb := infrastructure.GetRedis()
	if rdb == nil {
		return
	}
	if err := rdb.Del(ctx, homeInfoCacheKey).Err(); err != nil {
		slog.Warn("清除首页聚合缓存失败", "error", err)
	}
}

// invalidateAdminDashboardCache 清除后台仪表盘缓存（评论/用户等写操作后可调用）
func invalidateAdminDashboardCache(ctx context.Context) {
	rdb := infrastructure.GetRedis()
	if rdb == nil {
		return
	}
	if err := rdb.Del(ctx, adminDashboardCacheKey).Err(); err != nil {
		slog.Warn("清除后台仪表盘缓存失败", "error", err)
	}
}

// invalidateHomeCaches 同时清除首页与后台仪表盘缓存
func invalidateHomeCaches(ctx context.Context) {
	invalidateHomeInfoCache(ctx)
	invalidateAdminDashboardCache(ctx)
}
