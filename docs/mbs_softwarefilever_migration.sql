-- 软件文件版本表结构迁移脚本
-- 将SoftwareFile字段从TEXT类型改为LONGBLOB类型以支持二进制数据存储

-- 1. 备份现有数据（建议在执行前先备份整个表）
-- CREATE TABLE softwarefilever_backup AS SELECT * FROM softwarefilever;

-- 2. 修改表结构
ALTER TABLE softwarefilever MODIFY COLUMN SoftwareFile LONGBLOB COMMENT '文件';

-- 3. 验证表结构
DESCRIBE softwarefilever;

-- 注意事项：
-- 1. 执行前请务必备份数据
-- 2. 如果表中已有base64编码的数据，需要先解码后再执行迁移
-- 3. 建议在测试环境先验证迁移脚本
-- 4. 迁移后需要重启应用程序以使用新的模型结构 