package service

import (
	"strings"
	"testing"
	"time"

	"github.com/aurora-go/aurora/internal/model"
)

func TestBuildSocialUserDetails(t *testing.T) {
	now := time.Now()
	auth := &model.UserAuth{ID: 1015, UserID: 1025, Username: "openid-abc", LoginType: 3}
	info := &model.UserInfo{ID: 1025, Email: "qq@example.com", Nickname: "QQ用户", Avatar: "a.png", Intro: "hi", Website: "https://example.com", IsSubscribe: 1, IsDisable: 0}
	got := buildSocialUserDetails(auth, info, []string{"user"}, now)
	if got.ID != auth.ID || got.UserInfoID != info.ID {
		t.Errorf("会话ID错位: ID=%d UserInfoID=%d, want %d/%d", got.ID, got.UserInfoID, auth.ID, info.ID)
	}
	if got.Username != auth.Username || got.LoginType != 3 || got.Email != info.Email || got.Nickname != info.Nickname || got.IsDisable != 0 {
		t.Errorf("会话字段不完整: %+v", got)
	}
	if len(got.Roles) != 1 || got.Roles[0] != "user" {
		t.Errorf("角色错误: %v", got.Roles)
	}
}

func TestResolveArticleOrder(t *testing.T) {
	tests := []struct {
		name    string
		sort    string
		order   string
		want    string
		wantErr bool
	}{
		{"默认排序", "", "", "is_top DESC, create_time DESC", false},
		{"白名单字段 createTime", "createTime", "asc", "create_time ASC", false},
		{"白名单字段 is_top", "is_top", "", "is_top DESC", false},
		{"非法字段拒绝", "id; DROP TABLE t_article", "", "", true},
		{"SQL 表达式拒绝", "(case when 1=1 then id else create_time end)", "asc", "", true},
		{"非法排序方向拒绝", "id", "sideways", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveArticleOrder(tt.sort, tt.order)
			if (err != nil) != tt.wantErr {
				t.Fatalf("resolveArticleOrder(%q,%q) err=%v wantErr=%v", tt.sort, tt.order, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("resolveArticleOrder(%q,%q)=%q want %q", tt.sort, tt.order, got, tt.want)
			}
		})
	}
}

func TestBuildArticleExcerpt(t *testing.T) {
	longContent := strings.Repeat("中文内容", 100)
	a := &model.Article{ArticleAbstract: "  手工摘要  ", ArticleContent: longContent}
	if got := buildArticleExcerpt(a, 20); got != "手工摘要" {
		t.Errorf("优先摘要失败: got %q", got)
	}

	a2 := &model.Article{ArticleContent: "<p>正文<b>加粗</b>内容</p>\n\n" + longContent}
	got := buildArticleExcerpt(a2, 10)
	if strings.Contains(got, "<") || !strings.HasPrefix(got, "正文加粗内容") {
		t.Errorf("正文摘要清洗/截断异常: %q", got)
	}
	if !strings.HasSuffix(got, "...") {
		t.Errorf("超长摘要应带省略号: %q", got)
	}

	if got := buildArticleExcerpt(nil, 10); got != "" {
		t.Errorf("nil 文章摘要应为空: %q", got)
	}

	md := &model.Article{ArticleContent: "# 标题\n\n> 引用内容 **加粗** `code`"}
	if got := excerptFromText(md.ArticleContent, 50); strings.ContainsAny(got, "#>`*") {
		t.Errorf("Markdown 标记未清除: %q", got)
	}
}

func TestNormalizeCommentContent(t *testing.T) {
	ok, err := normalizeCommentContent("  <b>你好</b>  ")
	if err != nil || ok != "你好" {
		t.Errorf("去标签失败: ok=%q err=%v", ok, err)
	}
	if _, err := normalizeCommentContent("   "); err == nil {
		t.Error("空评论应报错")
	}
	if got, err := normalizeCommentContent("<script>alert(1)</script>"); err == nil && strings.Contains(got, "<") {
		t.Errorf("script 标签未去除: %q", got)
	}
	if _, err := normalizeCommentContent(strings.Repeat("字", 1001)); err == nil {
		t.Error("超长评论应报错")
	}
	xss, err := normalizeCommentContent("hello <img src=x onerror=alert(1)>world")
	if err != nil || strings.Contains(strings.ToLower(xss), "<img") || strings.Contains(strings.ToLower(xss), "onerror") {
		t.Errorf("XSS payload 未清洗: %q err=%v", xss, err)
	}
}

func TestSanitizeExportFilename(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"空白回退", "   ", "article"},
		{"路径穿越清理", "../../etc/passwd", "etc_passwd"},
		{"普通中文标题", "Aurora 博客/介绍", "Aurora 博客_介绍"},
		{"首尾点号清理", "..标题..", "标题"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeExportFilename(tt.in)
			if got != tt.want {
				t.Errorf("sanitizeExportFilename(%q)=%q want %q", tt.in, got, tt.want)
			}
			if strings.ContainsAny(got, "/\\:") {
				t.Errorf("清理后仍含非法路径字符: %q", got)
			}
		})
	}
	long := strings.Repeat("字", 200)
	if got := sanitizeExportFilename(long); len([]rune(got)) > 80 {
		t.Errorf("文件名未限制长度: runes=%d", len([]rune(got)))
	}
}
