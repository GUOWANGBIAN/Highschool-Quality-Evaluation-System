-- 测试数据初始化脚本
-- 请通过 API 注册测试用户，或使用 scripts/seed.sh 脚本

-- 插入省级组织架构
INSERT INTO organization (parent_id, org_type, name, code, sort_order) VALUES
(NULL, 'province', '测试省教育厅', 'PROV001', 1)
ON CONFLICT (code) DO NOTHING;

-- 插入市级组织
INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'city', '测试市教育局', 'CITY001', 1 FROM organization WHERE code = 'PROV001'
ON CONFLICT (code) DO NOTHING;

INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'city', '第二市教育局', 'CITY002', 2 FROM organization WHERE code = 'PROV001'
ON CONFLICT (code) DO NOTHING;

-- 插入区县组织
INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'district', '第一区教育局', 'DIST001', 1 FROM organization WHERE code = 'CITY001'
ON CONFLICT (code) DO NOTHING;

INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'district', '第二区教育局', 'DIST002', 2 FROM organization WHERE code = 'CITY001'
ON CONFLICT (code) DO NOTHING;

-- 插入学校
INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'school', '第一中学', 'SCH001', 1 FROM organization WHERE code = 'DIST001'
ON CONFLICT (code) DO NOTHING;

INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'school', '第二中学', 'SCH002', 2 FROM organization WHERE code = 'DIST001'
ON CONFLICT (code) DO NOTHING;

-- 插入年级
INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'grade', '高一年级', 'GRD001', 1 FROM organization WHERE code = 'SCH001'
ON CONFLICT (code) DO NOTHING;

INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'grade', '高二年级', 'GRD002', 2 FROM organization WHERE code = 'SCH001'
ON CONFLICT (code) DO NOTHING;

INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'grade', '高三年级', 'GRD003', 3 FROM organization WHERE code = 'SCH001'
ON CONFLICT (code) DO NOTHING;

-- 插入班级
INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'class', '高三(1)班', 'CLS001', 1 FROM organization WHERE code = 'GRD003'
ON CONFLICT (code) DO NOTHING;

INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'class', '高三(2)班', 'CLS002', 2 FROM organization WHERE code = 'GRD003'
ON CONFLICT (code) DO NOTHING;

INSERT INTO organization (parent_id, org_type, name, code, sort_order)
SELECT id, 'class', '高三(3)班', 'CLS003', 3 FROM organization WHERE code = 'GRD003'
ON CONFLICT (code) DO NOTHING;

-- 测试账号说明：
-- 请通过 API 注册测试用户
-- 密码: 123456
-- 账号: admin (省级管理员), city_admin (市级管理员), district_admin (区县管理员)
--       school_admin (学校管理员), teacher (班主任), student (学生)
