/*
 Navicat Premium Dump SQL

 Source Server         : local_mysql8.0.36
 Source Server Type    : MySQL
 Source Server Version : 80036 (8.0.36)
 Source Host           : localhost:3306
 Source Schema         : pansoso

 Target Server Type    : MySQL
 Target Server Version : 80036 (8.0.36)
 File Encoding         : 65001

 Date: 27/11/2026 19:30:36
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for admin_user
-- ----------------------------
DROP TABLE IF EXISTS `admin_user`;
CREATE TABLE `admin_user`  (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT,
  `username` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `password_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `created_at` datetime NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_username`(`username` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT = '后台管理员' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of admin_user
-- ----------------------------
-- 管理员账号不在此处写入：程序首次启动时按环境变量 PANSOSO_ADMIN_USER / PANSOSO_ADMIN_PASS
-- 自动创建（默认 admin / admin123，生产环境务必通过环境变量覆盖）。

-- ----------------------------
-- Table structure for category
-- ----------------------------
DROP TABLE IF EXISTS `category`;
CREATE TABLE `category`  (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `slug` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT 'URL别名（英文/拼音）',
  `sort` int NULL DEFAULT 0,
  `seo_title` varchar(120) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '',
  `seo_description` varchar(250) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '',
  `seo_keywords` varchar(150) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '',
  `is_home` tinyint NOT NULL DEFAULT 1 COMMENT '1=首页推荐（展示在首页），0=仅导航与分类页',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_slug`(`slug` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 7 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT = '分类表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of category
-- ----------------------------
INSERT INTO `category` VALUES (1, '小学', 'xiaoxue', 1, '', '', '', 1);
INSERT INTO `category` VALUES (2, '初中', 'chuzhong', 2, '', '', '', 1);
INSERT INTO `category` VALUES (3, '高中', 'gaozhong', 3, '', '', '', 1);
INSERT INTO `category` VALUES (4, '英语', 'yingyu', 4, '', '', '', 1);
INSERT INTO `category` VALUES (5, '数学', 'shuxue', 5, '', '', '', 1);
INSERT INTO `category` VALUES (6, '考研', 'kaoyan', 6, '', '', '', 1);

-- ----------------------------
-- Table structure for ingest_log
-- ----------------------------
DROP TABLE IF EXISTS `ingest_log`;
CREATE TABLE `ingest_log`  (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT,
  `created_at` datetime NULL DEFAULT CURRENT_TIMESTAMP,
  `total` int UNSIGNED NULL DEFAULT 0,
  `created` int UNSIGNED NULL DEFAULT 0,
  `updated` int UNSIGNED NULL DEFAULT 0,
  `duplicated` int UNSIGNED NULL DEFAULT 0,
  `errors` smallint UNSIGNED NULL DEFAULT 0,
  `error_detail` text CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT = '提交接口日志' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of ingest_log
-- ----------------------------

-- ----------------------------
-- Table structure for resource
-- ----------------------------
DROP TABLE IF EXISTS `resource`;
CREATE TABLE `resource`  (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT,
  `title` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '资源标题',
  `share_id` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT '网盘分享唯一标识（去重主键）',
  `link_url` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '' COMMENT '网盘分享链接',
  `link_code` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '' COMMENT '提取码',
  `source` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '' COMMENT '来源渠道标识',
  `category_id` int UNSIGNED NOT NULL DEFAULT 0,
  `cover` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '' COMMENT '封面图URL（可空）',
  `summary` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '' COMMENT '摘要',
  `content` text CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL COMMENT '详细介绍',
  `publish_date` date NULL DEFAULT NULL,
  `view_count` int UNSIGNED NULL DEFAULT 0,
  `status` tinyint NULL DEFAULT 1 COMMENT '1正常 0下架 -1死链',
  `title_hash` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT '规范化标题MD5（去重备用键）',
  `seo_title` varchar(120) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '' COMMENT '为空则自动生成',
  `seo_description` varchar(250) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '' COMMENT '为空则自动截取',
  `seo_keywords` varchar(150) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT '' COMMENT '为空则自动提取',
  `created_at` datetime NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_share`(`share_id` ASC) USING BTREE,
  UNIQUE INDEX `uk_title`(`title_hash` ASC) USING BTREE,
  INDEX `idx_cat_status_date`(`category_id` ASC, `status` ASC, `publish_date` ASC) USING BTREE,
  INDEX `idx_status_date`(`status` ASC, `publish_date` ASC) USING BTREE,
  FULLTEXT INDEX `ft_search`(`title`, `summary`) WITH PARSER `ngram`
) ENGINE = InnoDB AUTO_INCREMENT = 12 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT = '资源主表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of resource
-- ----------------------------
INSERT INTO `resource` VALUES (1, '2027版初中万唯情境题与中考新考法汇总', 'demo-1', 'https://pan.quark.cn/s/demo0001', '6h2q', 'seed', 2, '', '2027版初中万唯情境题与中考新考法，7-9年级全科目，高清PDF可打印。', '万唯情境题与中考新考法全套资源，包含 7-9 年级全科目，高清 PDF 可直接打印。', '2026-11-27', 136, 1, NULL, '', '', '', '2026-11-27 09:02:49', '2026-11-27 11:19:35');
INSERT INTO `resource` VALUES (2, '2027版初中《卷霸同步测试卷》9年级全册（道法）', 'demo-2', 'https://pan.quark.cn/s/demo0002', '', 'seed', 2, '', '2027版初中卷霸同步测试卷，道法9年级全册，含答案解析。', '卷霸同步测试卷道法全册，同步练习加单元测试，附答案详解。', '2026-11-27', 96, 1, NULL, '', '', '', '2026-11-27 09:02:49', '2026-11-27 09:02:49');
INSERT INTO `resource` VALUES (3, '25春1-6下册语文《53全优卷》清晰版', 'demo-3', 'https://pan.quark.cn/s/demo0003', '3f8k', 'seed', 1, '', '25春1-6年级下册语文53全优卷，清晰扫描版。', '53全优卷语文1-6年级下册，高清扫描，含答案。', '2026-11-27', 211, 1, NULL, '', '', '', '2026-11-27 09:02:49', '2026-11-27 11:18:37');
INSERT INTO `resource` VALUES (4, '26秋《亮点激活提优天天练》3-6年级英语（同步听力）', 'demo-4', 'https://pan.quark.cn/s/demo0004', '', 'seed', 1, '', '26秋亮点激活提优天天练英语3-6年级，冀教版同步听力。', '亮点激活提优天天练英语，含同步听力音频与答案。', '2026-11-27', 76, 1, NULL, '', '', '', '2026-11-27 09:02:49', '2026-11-27 11:08:30');
INSERT INTO `resource` VALUES (5, '2026版高中《教材划重点》必修上册（语文人教版）', 'demo-5', 'https://pan.quark.cn/s/demo0005', 'ax31', 'seed', 3, '', '2026版高中教材划重点必修上册语文人教版，含课时精讲。', '教材划重点语文必修上册，考点精讲与例题精析。', '2026-11-27', 88, 1, NULL, '', '', '', '2026-11-27 09:02:49', '2026-11-27 09:02:49');
INSERT INTO `resource` VALUES (6, '高考专题复习全科资料库', 'demo-6', 'https://pan.quark.cn/s/demo0006', '', 'seed', 3, '', '高考专题复习全科资料库，二轮三轮全覆盖。', '高考二轮专题复习资料，全科汇总，持续更新。', '2026-11-27', 156, 1, NULL, '', '', '', '2026-11-27 09:02:49', '2026-11-27 09:02:49');
INSERT INTO `resource` VALUES (7, '英语全套单词视频 - 2026考研核心', 'demo-7', 'https://pan.quark.cn/s/demo0007', '9pm2', 'seed', 6, '', '2026考研核心单词视频全集，配套讲义。', '考研核心词汇精讲视频，按高频词分类，附讲义。', '2026-11-27', 132, 1, NULL, '', '', '', '2026-11-27 09:02:49', '2026-11-27 09:02:49');
INSERT INTO `resource` VALUES (8, '2026考研专业课全程班（线性代数）', 'demo-8', 'https://pan.quark.cn/s/demo0008', '', 'seed', 6, '', '考研数学线性代数全程班，基础到强化。', '线性代数基础班加强化班全程视频与讲义。', '2026-11-27', 64, 1, NULL, '', '', '', '2026-11-27 09:02:49', '2026-11-27 09:02:49');
INSERT INTO `resource` VALUES (9, '小学数学每日一练（口算竖式）', 'demo-9', 'https://pan.quark.cn/s/demo0009', '', 'seed', 5, '', '小学数学每日一练，口算竖式计算题合集。', '1-6年级口算每日一练，可打印，含答案。', '2026-11-27', 47, 1, NULL, '', '', '', '2026-11-27 09:02:49', '2026-11-27 09:02:49');
INSERT INTO `resource` VALUES (10, '2027高质量资料合集（英语听说读写）', 'demo-10', 'https://pan.quark.cn/s/demo0010', '4x7n', 'seed', 4, '', '2027高质量英语资料合集，听说读写全覆盖。', '英语听说读写训练资料合集，含音频与解析。', '2026-11-27', 58, 1, NULL, '', '', '', '2026-11-27 09:02:49', '2026-11-27 09:02:49');

-- ----------------------------
-- Table structure for resource_tag
-- ----------------------------
DROP TABLE IF EXISTS `resource_tag`;
CREATE TABLE `resource_tag`  (
  `resource_id` int UNSIGNED NOT NULL,
  `tag_id` int UNSIGNED NOT NULL,
  PRIMARY KEY (`resource_id`, `tag_id`) USING BTREE,
  INDEX `idx_tag`(`tag_id` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT = '资源-标签关联' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of resource_tag
-- ----------------------------
INSERT INTO `resource_tag` VALUES (1, 1);
INSERT INTO `resource_tag` VALUES (1, 2);
INSERT INTO `resource_tag` VALUES (2, 2);
INSERT INTO `resource_tag` VALUES (3, 3);
INSERT INTO `resource_tag` VALUES (3, 4);
INSERT INTO `resource_tag` VALUES (5, 4);
INSERT INTO `resource_tag` VALUES (9, 4);
INSERT INTO `resource_tag` VALUES (6, 5);
INSERT INTO `resource_tag` VALUES (5, 6);
INSERT INTO `resource_tag` VALUES (6, 6);

-- ----------------------------
-- Table structure for tag
-- ----------------------------
DROP TABLE IF EXISTS `tag`;
CREATE TABLE `tag`  (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '标签名，如：万唯、53全优卷',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_name`(`name` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 7 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT = '标签表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of tag
-- ----------------------------
INSERT INTO `tag` VALUES (3, '53全优卷');
INSERT INTO `tag` VALUES (1, '万唯');
INSERT INTO `tag` VALUES (2, '中考');
INSERT INTO `tag` VALUES (4, '人教版');
INSERT INTO `tag` VALUES (5, '真题');
INSERT INTO `tag` VALUES (6, '高考');

SET FOREIGN_KEY_CHECKS = 1;
