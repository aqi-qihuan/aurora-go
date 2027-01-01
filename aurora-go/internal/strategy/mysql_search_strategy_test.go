package strategy

import (
	"strings"
	"testing"

	"github.com/aurora-go/aurora/internal/model"
)

func TestExtractAndHighlight_ChineseRuneIndex(t *testing.T) {
	content := "这是一个用于测试中文搜索高亮的较长文章内容，关键词出现在比较靠后的位置，用来验证按字符索引截取不会越界也不会错位：中文搜索"
	keyword := "中文搜索"
	idx := indexOfIgnoreCase(content, keyword)
	if idx < 0 {
		t.Fatalf("indexOfIgnoreCase 未找到关键词")
	}
	got := extractAndHighlight(content, idx, keyword, keyword, true, 15, 35)
	if !strings.Contains(got, PreTag+keyword+PostTag) {
		t.Errorf("高亮结果未包含关键词标记: %q", got)
	}
	if !strings.Contains(got, "较长文章内容") || !strings.Contains(got, "中文搜索") {
		t.Errorf("上下文截取错位: %q", got)
	}
}

func TestHighlightArticle_ChineseNoPanic(t *testing.T) {
	s := &MySQLSearchStrategy{}
	art := model.Article{
		ArticleTitle:   "中文标题测试",
		ArticleContent: strings.Repeat("前文内容", 30) + "中文搜索" + strings.Repeat("后文内容", 30),
	}
	res := s.highlightArticle(art, "中文搜索", "中文搜索")
	if res == nil {
		t.Fatal("highlightArticle 返回 nil")
	}
	content, _ := (*res)["articleContent"].(string)
	if !strings.Contains(content, PreTag+"中文搜索"+PostTag) {
		t.Errorf("内容高亮异常: %q", content)
	}
}
