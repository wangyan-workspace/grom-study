-- models/nav.go 对应的导航表
-- 执行：mysql -u root -p --default-character-set=utf8mb4 gin < sql/nav.sql

USE `gin`;

CREATE TABLE IF NOT EXISTS `nav` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `title` longtext COMMENT '导航标题',
  `url` longtext COMMENT '导航链接',
  `status` bigint DEFAULT NULL COMMENT '状态：1 启用，0 禁用',
  `sort` bigint DEFAULT NULL COMMENT '排序：值越小越靠前',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='导航菜单';

-- 练习数据：覆盖 Id=21、id IN (3,5,6)、3<id<9、BETWEEN 3 AND 9、LIKE '%会%' 等查询
INSERT INTO `nav` (`id`, `title`, `url`, `status`, `sort`) VALUES
  (1, '首页', '/', 1, 1),
  (2, '新闻资讯', '/news', 1, 2),
  (3, '用户管理', '/admin/user', 1, 3),
  (4, '文章管理', '/admin/article', 1, 4),
  (5, '旧版入口', '/old', 0, 99),
  (6, '会员中心', '/member', 1, 6),
  (7, '帮助中心', '/help', 1, 7),
  (8, '关于我们', '/about', 1, 8),
  (9, '商务合作', '/cooperation', 0, 9),
  (21, '会议预约', '/meeting', 1, 21) AS new
ON DUPLICATE KEY UPDATE
  `title` = new.`title`,
  `url` = new.`url`,
  `status` = new.`status`,
  `sort` = new.`sort`;

SELECT `id`, `title`, `url`, `status`, `sort`
FROM `nav`
ORDER BY `sort` ASC, `id` ASC;
