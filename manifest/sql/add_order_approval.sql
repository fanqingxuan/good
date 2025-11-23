-- 为报价单表添加审批相关字段
-- 注意：此迁移会将现有的status值进行转换
-- 旧的 status: 0已废弃，1有效
-- 新的 status: 0已废弃，1待审批，2已审批

-- 添加审批人和审批时间字段
ALTER TABLE `order` ADD COLUMN `approved_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '审批人ID' AFTER `updated_at`;
ALTER TABLE `order` ADD COLUMN `approved_at` DATETIME DEFAULT NULL COMMENT '审批时间' AFTER `approved_by`;

-- 更新status字段注释
ALTER TABLE `order` MODIFY COLUMN `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：0已废弃，1待审批，2已审批';
