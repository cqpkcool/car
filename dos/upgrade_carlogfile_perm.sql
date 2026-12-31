-- ============================================================
-- MBS 老系统升级：日志文件管理 按钮级权限（查询 / 删除 / 批量删除）
--
-- 特点：可重复执行（幂等）；所有 id 动态取值，不写死 898/336/989 之类
--       只给超级管理员角色自动补绑，其它角色请在
--       系统管理 → 角色管理 → 分配菜单权限 里手动勾选
--
-- 执行前请先备份：
--   mysqldump -uroot -p <库名> sys_menu sys_role_menu > menu_backup.sql
--
-- 注意：本脚本只管数据库。界面按钮显隐还依赖
--   templates/car/car_logfile/list_car_logfile.html（覆盖文件即可）
--   以及重新编译的 mbs.exe（接口 403 校验，必须换二进制并重启）
-- ============================================================

-- ---------- 步骤 0：前置检查（先看结果再往下）----------
-- 0.1 日志文件菜单，应恰好 1 行
SELECT id, name, path FROM sys_menu WHERE path = '/view/car/carlogfile/index';
-- 0.2 设备管理根目录，应恰好 1 行
SELECT id, name, path FROM sys_menu WHERE path = '/car';
-- 0.3 超管角色，应恰好 1 行（按 is_system_admin 或 role_code 认定，取并集）
SELECT id, role_name, role_code, is_system_admin FROM sys_roles
 WHERE is_system_admin = 1 OR role_code = 'SUPER_ADMIN';
-- 0.4 升级前应查不到 carlogfile 的这三个按钮（有输出说明已执行过）
SELECT id, permission FROM sys_menu
 WHERE permission IN ('search','delete','deleteBatch') AND path LIKE '/view/car/carlogfile/%';

-- ---------- 步骤 1：新增 3 个按钮权限节点（type=3，挂在"日志文件"菜单下）----------
INSERT INTO sys_menu (root_id, parent_id, name, path, component, icon, sort, type, permission, status)
SELECT r.id, m.id, '日志文件查询', '/view/car/carlogfile/search', '/api/car/carlogfile/search', '', 5, 3, 'search', 1
FROM sys_menu m JOIN sys_menu r ON r.path = '/car'
WHERE m.path = '/view/car/carlogfile/index'
  AND NOT EXISTS (SELECT 1 FROM (SELECT id, parent_id, type, path FROM sys_menu) t
                   WHERE t.parent_id = m.id AND t.type = 3 AND t.path = '/view/car/carlogfile/search');

INSERT INTO sys_menu (root_id, parent_id, name, path, component, icon, sort, type, permission, status)
SELECT r.id, m.id, '日志文件删除', '/view/car/carlogfile/delete', '/api/car/carlogfile/delete', '', 6, 3, 'delete', 1
FROM sys_menu m JOIN sys_menu r ON r.path = '/car'
WHERE m.path = '/view/car/carlogfile/index'
  AND NOT EXISTS (SELECT 1 FROM (SELECT id, parent_id, type, path FROM sys_menu) t
                   WHERE t.parent_id = m.id AND t.type = 3 AND t.path = '/view/car/carlogfile/delete');

INSERT INTO sys_menu (root_id, parent_id, name, path, component, icon, sort, type, permission, status)
SELECT r.id, m.id, '日志文件批量删除', '/view/car/carlogfile/deleteBatch', '/api/car/carlogfile/deleteBatch', '', 7, 3, 'deleteBatch', 1
FROM sys_menu m JOIN sys_menu r ON r.path = '/car'
WHERE m.path = '/view/car/carlogfile/index'
  AND NOT EXISTS (SELECT 1 FROM (SELECT id, parent_id, type, path FROM sys_menu) t
                   WHERE t.parent_id = m.id AND t.type = 3 AND t.path = '/view/car/carlogfile/deleteBatch');

-- ---------- 步骤 2：只给超级管理员角色补绑这 3 个按钮 ----------
-- 刻意不给其它角色自动补绑：避免升级即放开删除权限。
-- 其它角色请到 系统管理 → 角色管理 → 分配菜单权限 勾选后保存。
INSERT INTO sys_role_menu (role_id, menu_id)
SELECT s.id, n.id
FROM sys_roles s
JOIN sys_menu m ON m.path = '/view/car/carlogfile/index'
JOIN sys_menu n ON n.parent_id = m.id AND n.type = 3 AND n.path LIKE '/view/car/carlogfile/%'
LEFT JOIN sys_role_menu x ON x.role_id = s.id AND x.menu_id = n.id
WHERE (s.is_system_admin = 1 OR s.role_code = 'SUPER_ADMIN')
  AND x.menu_id IS NULL;

-- ---------- 步骤 3：验收 ----------
-- 3.1 应有 3 行：search / delete / deleteBatch
SELECT id, parent_id, name, path, component, type, permission, status
FROM sys_menu
WHERE permission IN ('search','delete','deleteBatch') AND path LIKE '/view/car/carlogfile/%';

-- 3.2 哪些角色已绑定（预期只有超管 1 行，btn_count=3）
SELECT rm.role_id, r.role_name, COUNT(*) AS btn_count
FROM sys_role_menu rm
JOIN sys_menu m ON m.id = rm.menu_id
LEFT JOIN sys_roles r ON r.id = rm.role_id
WHERE m.type = 3 AND m.path LIKE '/view/car/carlogfile/%'
GROUP BY rm.role_id, r.role_name;

-- ============================================================
-- 回滚（撤销本次升级）
-- DELETE rm FROM sys_role_menu rm JOIN sys_menu m ON rm.menu_id = m.id
--  WHERE m.type = 3 AND m.path LIKE '/view/car/carlogfile/%';
-- DELETE FROM sys_menu WHERE type = 3 AND path LIKE '/view/car/carlogfile/%';
-- ============================================================