package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/aurora-go/aurora/internal/dto"
	"github.com/aurora-go/aurora/internal/infrastructure/search"
	"github.com/aurora-go/aurora/internal/model"
	"gorm.io/gorm"
)

// ESSyncJob Elasticsearch全量数据同步任务
// 对标 Java AuroraQuartz.importDataIntoES() (手动触发, Go版改为自动定时)
//
// 业务逻辑:
// 1. 删除现有ES索引 (删除后重建, 保证数据一致性)
// 2. 查询所有已发布文章
// 3. 逐条索引到ES (Article → ArticleSearchDTO → ES.index)
// 4. 错误容错: 单条失败不影响其他文章
//
// Go增强点:
//   - 使用 BulkIndex 批量索引提升性能 (替代逐条index)
//   - 支持分批处理 (每批100条, 避免内存溢出)
//   - ES未启用时自动跳过
type ESSyncJob struct {
	db *gorm.DB
}

// NewESSyncJob 创建ES全量同步任务实例
func NewESSyncJob(db *gorm.DB) *ESSyncJob {
	return &ESSyncJob{db: db}
}

const (
	esSyncBatchSize = 100 // 每批处理的文档数量
	esIndexName     = "article"
)

// Run 执行ES全量同步（增量 upsert + 清理陈旧文档，不删除重建索引，同步期间搜索不中断）
func (j *ESSyncJob) Run(ctx context.Context, params ...interface{}) error {
	if search.Client == nil {
		slog.Warn("Elasticsearch客户端未启用, 跳过ES全量同步")
		return nil
	}

	startTime := time.Now()
	fullIndexName := search.Client.GetFullIndexName(esIndexName)
	slog.Info("开始ES文章同步...", "index", fullIndexName)

	// Step 1: 确保索引存在且具备 IK 分词 mapping（已存在则为 no-op，不再先删索引导致搜索中断）
	if err := search.Client.CreateIndex(ctx, fullIndexName, search.ArticleIndexMapping()); err != nil {
		return fmt.Errorf("确保 ES 索引存在失败: %w", err)
	}

	// Step 2: 分页读取所有公开未删除文章，按文档 _id upsert 到 ES
	offset := 0
	batchNum := 0
	total := 0
	failedBatches := 0
	keepIDs := make([]string, 0, 128)

	for {
		var articles []model.Article
		query := j.db.WithContext(ctx).
			Where("is_delete = 0 AND status = 1").
			Order("id ASC").
			Limit(esSyncBatchSize).
			Offset(offset)

		if err := query.Find(&articles).Error; err != nil {
			return fmt.Errorf("查询文章失败: %w", err)
		}
		if len(articles) == 0 {
			break
		}

		batchNum++
		if err := search.Client.BulkIndex(ctx, fullIndexName, articles); err != nil {
			failedBatches++
			slog.Error("批量索引失败", "batch", batchNum, "count", len(articles), "error", err)
		} else {
			for i := range articles {
				keepIDs = append(keepIDs, strconv.FormatUint(uint64(articles[i].ID), 10))
			}
			slog.Debug("批次索引成功", "batch", batchNum, "count", len(articles))
		}

		total += len(articles)
		offset += len(articles)
		if len(articles) == esSyncBatchSize {
			time.Sleep(100 * time.Millisecond)
		}
	}

	if failedBatches > 0 {
		return fmt.Errorf("ES 同步有 %d 个批次失败，跳过陈旧文档清理以保留旧数据", failedBatches)
	}

	// Step 3: 清理 ES 中已不存在/已下线/已删除的陈旧文档
	if err := search.Client.DeleteDocumentsNotIn(ctx, fullIndexName, keepIDs); err != nil {
		return fmt.Errorf("清理 ES 陈旧文档失败: %w", err)
	}

	slog.Info("ES 文章同步完成",
		"total_articles", total,
		"batches", batchNum,
		"kept_docs", len(keepIDs),
		"duration", time.Since(startTime).String(),
		"index", fullIndexName,
	)
	return nil
}

// ArticleToSearchDTO 将Article模型转换为ES搜索DTO (对标Java BeanCopyUtil.copyObject(article, ArticleSearchDTO.class))
func ArticleToSearchDTO(a model.Article) dto.ArticleSearchDTO {
	return dto.ArticleSearchDTO{
		ID:             a.ID,
		ArticleTitle:   a.ArticleTitle,
		ArticleContent: a.ArticleContent,
	}
}
