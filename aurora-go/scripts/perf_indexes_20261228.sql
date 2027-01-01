-- ============================================================
-- Aurora P0 性能优化：核心表二级索引（2026-12-28）
-- 适用：生产库 aurora（MySQL 8）
-- 已在 2027-01-01 线上执行；新环境初始化后可按需执行一次
-- 注意：ALTER TABLE ADD INDEX 非幂等，重复执行会报 Duplicate key name
-- ============================================================

ALTER TABLE t_article
  ADD INDEX idx_article_pub_list (is_delete, status, is_top, create_time),
  ADD INDEX idx_article_category (category_id, is_delete, status);

ALTER TABLE t_comment
  ADD INDEX idx_comment_topic (topic_id, type, is_review, create_time),
  ADD INDEX idx_comment_review_list (is_review, parent_id, create_time),
  ADD INDEX idx_comment_type_review (type, is_review);

ALTER TABLE t_talk
  ADD INDEX idx_talk_status_time (status, create_time);

ALTER TABLE t_job_log
  ADD INDEX idx_joblog_time (create_time),
  ADD INDEX idx_joblog_job (job_id);

ALTER TABLE t_operation_log
  ADD INDEX idx_oplog_time (create_time);

ALTER TABLE t_unique_view
  ADD INDEX idx_uniqueview_time (create_time);

ALTER TABLE t_portfolio
  ADD INDEX idx_portfolio_visible_featured (is_visible, is_featured, sort);
