-- 产品管理系统数据库表结构

-- 单位表
CREATE TABLE IF NOT EXISTS `unit` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '单位ID',
  `name` varchar(50) NOT NULL COMMENT '单位名称',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0已删除，1有效',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='单位表';

-- 产品表
CREATE TABLE IF NOT EXISTS `product` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '产品ID',
  `name` varchar(200) NOT NULL COMMENT '产品名称',
  `pinyin` varchar(200) NOT NULL COMMENT '产品首字母',
  `code` varchar(100) DEFAULT NULL COMMENT '产品编号',
  `unit_id` bigint unsigned DEFAULT NULL COMMENT '单位ID',
  `spec` varchar(200) DEFAULT NULL COMMENT '规格',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0已删除，1有效',
  `tax_price` decimal(10,2) DEFAULT NULL COMMENT '含税价格',
  `tax_rate` decimal(5,2) DEFAULT NULL COMMENT '税点',
  `work_hours` decimal(10,2) DEFAULT 0.00 COMMENT '工时(小时)',
  `is_system` tinyint NOT NULL DEFAULT 1 COMMENT '是否系统内置：0否，1是',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_unit_id` (`unit_id`),
  KEY `idx_status` (`status`),
  KEY `idx_search` (`name`, `pinyin`, `code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='产品表';

-- 自定义属性表
CREATE TABLE IF NOT EXISTS `custom_attr` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '属性ID',
  `attr_name` varchar(100) NOT NULL COMMENT '属性名称',
  `attr_type` varchar(50) NOT NULL COMMENT '属性类型：text,textarea,radio,select,date,time,datetime,number',
  `is_required` tinyint NOT NULL DEFAULT 0 COMMENT '是否必填：0否，1是',
  `default_value` text COMMENT '默认值',
  `options` text COMMENT '选项值(使用|分隔，用于radio,select类型)',
  `sort_order` int DEFAULT 0 COMMENT '排序',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0已删除，1有效',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='自定义属性表';

-- 产品自定义属性值表
CREATE TABLE IF NOT EXISTS `product_custom_attr_value` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `product_id` bigint unsigned NOT NULL COMMENT '产品ID',
  `attr_id` bigint unsigned NOT NULL COMMENT '属性ID',
  `attr_value` text COMMENT '属性值',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_attr_id` (`attr_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='产品自定义属性值表';

-- 报价单表
CREATE TABLE IF NOT EXISTS `order` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '报价单ID',
  `order_no` varchar(50) NOT NULL COMMENT '单号',
  `project_name` varchar(200) NOT NULL COMMENT '工程名称',
  `project_code` varchar(100) DEFAULT NULL COMMENT '工程编号',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0已废弃，1待审批，2已审批',
  `remark` text COMMENT '备注',
  `created_by` bigint unsigned DEFAULT NULL COMMENT '创建人ID',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  `approved_by` bigint unsigned DEFAULT NULL COMMENT '审批人ID',
  `approved_at` datetime DEFAULT NULL COMMENT '审批时间',
  `abandoned_by` bigint unsigned DEFAULT NULL COMMENT '废弃人ID',
  `abandoned_at` datetime DEFAULT NULL COMMENT '废弃时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_order_no` (`order_no`),
  KEY `idx_status` (`status`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='报价单表';

-- 报价单明细表
CREATE TABLE IF NOT EXISTS `order_item` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '报价单项ID',
  `order_id` bigint unsigned NOT NULL COMMENT '报价单ID',
  `product_id` bigint unsigned NOT NULL COMMENT '产品ID',
  `product_name` varchar(200) NOT NULL COMMENT '产品名称',
  `product_code` varchar(100) DEFAULT NULL COMMENT '产品编码',
  `pinyin` varchar(200) DEFAULT NULL COMMENT '首字母',
  `spec` varchar(200) DEFAULT NULL COMMENT '规格',
  `unit_price` decimal(10,2) DEFAULT NULL COMMENT '单价',
  `tax_rate` decimal(5,2) DEFAULT NULL COMMENT '税点',
  `quantity` decimal(10,2) NOT NULL DEFAULT 1.00 COMMENT '数量',
  `work_hours_total` decimal(10,2) DEFAULT 0.00 COMMENT '工时合计',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_order_id` (`order_id`),
  KEY `idx_product_id` (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='报价单明细表';

-- 用户表
CREATE TABLE IF NOT EXISTS `user` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '用户ID',
  `username` varchar(50) NOT NULL COMMENT '用户号',
  `password` varchar(200) NOT NULL COMMENT '密码(加密)',
  `user_type` tinyint NOT NULL DEFAULT 3 COMMENT '用户类型：1超级管理员，2普通管理员，3普通用户，4供应商',
  `real_name` varchar(100) NOT NULL COMMENT '真实姓名',
  `phone` varchar(20) DEFAULT NULL COMMENT '手机号',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0禁用，1启用',
  `approval_status` tinyint NOT NULL DEFAULT 1 COMMENT '审批状态：0待审批，1已审批',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`),
  KEY `idx_status` (`status`),
  KEY `idx_approval_status` (`approval_status`),
  KEY `idx_user_type` (`user_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- 插入默认管理员账号 (密码: admin123)
INSERT INTO `user` (`username`, `password`, `user_type`, `real_name`, `phone`, `status`, `approval_status`, `created_at`, `updated_at`)
VALUES ('admin', '0192023a7bbd73250516f069df18b500', 1, '系统管理员', '13800138000', 1, 1, NOW(), NOW());

 INSERT INTO `unit` (`name`, `status`, `created_at`, `updated_at`) VALUES
  ('袋', 1, NOW(), NOW()),
  ('克', 1, NOW(), NOW()),
  ('盒', 1, NOW(), NOW()),
  ('个', 1, NOW(), NOW()),
  ('根', 1, NOW(), NOW()),
  ('份', 1, NOW(), NOW()),
  ('件', 1, NOW(), NOW()),
  ('包', 1, NOW(), NOW()),
  ('斤', 1, NOW(), NOW()),
  ('瓶', 1, NOW(), NOW()),
  ('只', 1, NOW(), NOW()),
  ('片', 1, NOW(), NOW()),
  ('条', 1, NOW(), NOW()),
  ('块', 1, NOW(), NOW()),
  ('板', 1, NOW(), NOW()),
  ('桶', 1, NOW(), NOW()),
  ('毫升', 1, NOW(), NOW()),
  ('筒', 1, NOW(), NOW()),
  ('箱', 1, NOW(), NOW()),
  ('支', 1, NOW(), NOW()),
  ('升', 1, NOW(), NOW()),
  ('听', 1, NOW(), NOW()),
  ('公斤', 1, NOW(), NOW()),
  ('罐', 1, NOW(), NOW()),
  ('双', 1, NOW(), NOW()),
  ('付', 1, NOW(), NOW()),
  ('米', 1, NOW(), NOW()),
  ('副', 1, NOW(), NOW()),
  ('顶', 1, NOW(), NOW()),
  ('套', 1, NOW(), NOW()),
  ('打', 1, NOW(), NOW()),
  ('本', 1, NOW(), NOW()),
  ('张', 1, NOW(), NOW()),
  ('把', 1, NOW(), NOW()),
  ('节', 1, NOW(), NOW()),
  ('卷', 1, NOW(), NOW()),
  ('台', 1, NOW(), NOW()),
  ('层', 1, NOW(), NOW()),
  ('床', 1, NOW(), NOW()),
  ('对', 1, NOW(), NOW()),
  ('截', 1, NOW(), NOW()),
  ('组', 1, NOW(), NOW()),
  ('捆', 1, NOW(), NOW()),
  ('立方', 1, NOW(), NOW()),
  ('车', 1, NOW(), NOW()),
  ('吨', 1, NOW(), NOW()),
  ('平方', 1, NOW(), NOW()),
  ('元/㎡', 1, NOW(), NOW()),
  ('元/年', 1, NOW(), NOW()),
  ('平方米', 1, NOW(), NOW()),
  ('散装', 1, NOW(), NOW()),
  ('盏', 1, NOW(), NOW()),
  ('枚', 1, NOW(), NOW()),
  ('面', 1, NOW(), NOW()),
  ('幅', 1, NOW(), NOW()),
  ('元/个', 1, NOW(), NOW()),
  ('元/次/天', 1, NOW(), NOW()),
  ('辆', 1, NOW(), NOW()),
  ('盆', 1, NOW(), NOW()),
  ('批', 1, NOW(), NOW()),
  ('部', 1, NOW(), NOW()),
  ('扇', 1, NOW(), NOW()),
  ('株', 1, NOW(), NOW()),
  ('盘', 1, NOW(), NOW()),
  ('具', 1, NOW(), NOW()),
  ('元', 1, NOW(), NOW()),
  ('散称', 1, NOW(), NOW()),
  ('串', 1, NOW(), NOW()),
  ('杯', 1, NOW(), NOW()),
  ('碗', 1, NOW(), NOW()),
  ('提', 1, NOW(), NOW()),
  ('次', 1, NOW(), NOW()),
  ('头', 1, NOW(), NOW()),
  ('口', 1, NOW(), NOW()),
  ('筐', 1, NOW(), NOW()),
  ('框', 1, NOW(), NOW()),
  ('粒', 1, NOW(), NOW()),
  ('半', 1, NOW(), NOW()),
  ('千克', 1, NOW(), NOW()),
  ('和', 1, NOW(), NOW()),
  ('福', 1, NOW(), NOW()),
  ('项', 1, NOW(), NOW()),
  ('月', 1, NOW(), NOW()),
  ('束', 1, NOW(), NOW()),
  ('颗', 1, NOW(), NOW()),
  ('团', 1, NOW(), NOW()),
  ('枝', 1, NOW(), NOW()),
  ('朵', 1, NOW(), NOW()),
  ('匹', 1, NOW(), NOW()),
  ('壶', 1, NOW(), NOW()),
  ('扎', 1, NOW(), NOW()),
  ('坛', 1, NOW(), NOW()),
  ('㎡', 1, NOW(), NOW()),
  ('cm', 1, NOW(), NOW()),
  ('c㎡', 1, NOW(), NOW()),
  ('托', 1, NOW(), NOW()),
  ('夹', 1, NOW(), NOW()),
  ('抽', 1, NOW(), NOW());

ALTER TABLE product ADD COLUMN created_by INT UNSIGNED DEFAULT 0 COMMENT '创建人ID' AFTER is_system;
ALTER TABLE user ADD COLUMN user_type TINYINT UNSIGNED DEFAULT 1 COMMENT '用户类型：1=超级管理员，2=普通管理员，3=普通用户，4=供应商'
    AFTER username;

ALTER TABLE product ADD COLUMN install_price DECIMAL(10,2) DEFAULT 0 COMMENT '安装单价' AFTER tax_rate;

-- 计算器设备类型定义表
CREATE TABLE IF NOT EXISTS `calculator_device_type` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `type_code` varchar(50) NOT NULL COMMENT '类型编码(camera/nvr/hdd/cable等)',
  `type_name` varchar(100) NOT NULL COMMENT '类型名称',
  `spec_code` varchar(50) DEFAULT NULL COMMENT '规格编码(如16/32/4tb等)',
  `spec_name` varchar(100) DEFAULT NULL COMMENT '规格名称(如16路/32路/4TB等)',
  `sort` int DEFAULT 0 COMMENT '排序',
  `status` tinyint DEFAULT 1 COMMENT '状态:0禁用,1启用',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_type_spec` (`type_code`, `spec_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='计算器设备类型定义表';

-- 计算器设备类型与产品映射表
CREATE TABLE IF NOT EXISTS `calculator_device_product` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `device_type_id` int unsigned NOT NULL COMMENT '设备类型ID',
  `product_id` int unsigned NOT NULL COMMENT '关联产品ID',
  `is_default` tinyint DEFAULT 0 COMMENT '是否默认选项:0否,1是',
  `sort` int DEFAULT 0 COMMENT '排序',
  `status` tinyint DEFAULT 1 COMMENT '状态:0禁用,1启用',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_device_type` (`device_type_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备类型产品映射表';

-- 预置设备类型数据
INSERT INTO `calculator_device_type` (`type_code`, `type_name`, `spec_code`, `spec_name`, `sort`) VALUES
-- 摄像机（按分辨率区分）
('camera', '网络摄像机', '1080p', '1080P', 1),
('camera', '网络摄像机', '2k', '2K', 2),
('camera', '网络摄像机', '4k', '4K', 3),
-- NVR（按路数区分）
('nvr', '网络硬盘录像机', '16', '16路', 10),
('nvr', '网络硬盘录像机', '32', '32路', 11),
('nvr', '网络硬盘录像机', '64', '64路', 12),
('nvr', '网络硬盘录像机', '128', '128路', 13),
-- 硬盘（按容量区分）
('hdd', '监控专用硬盘', '4tb', '4TB', 20),
('hdd', '监控专用硬盘', '8tb', '8TB', 21),
('hdd', '监控专用硬盘', '16tb', '16TB', 22),
-- 线缆
('cable', '六类网络双绞线', NULL, NULL, 30),
-- 安装服务
('install', '安装与调试', NULL, NULL, 40),
-- 光纤设备
('fiberCable', '光纤线缆', NULL, NULL, 50),
('fiberBox', '光纤熔接盒', NULL, NULL, 51),
('fiberFlange', '光纤法兰', NULL, NULL, 52),
('fiberPigtail', '尾纤', NULL, NULL, 53),
('fiberPatch', '光纤跳线', NULL, NULL, 54);