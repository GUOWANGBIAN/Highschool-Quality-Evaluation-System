-- 省级综合素质评价系统数据库初始化脚本
-- PostgreSQL 14

-- 组织架构表（树形结构）
CREATE TABLE IF NOT EXISTS organization (
    id SERIAL PRIMARY KEY,
    parent_id INTEGER REFERENCES organization(id),
    org_type VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    code VARCHAR(50) UNIQUE NOT NULL,
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);
CREATE INDEX idx_org_parent ON organization(parent_id);
CREATE INDEX idx_org_type ON organization(org_type);

-- 用户表
CREATE TABLE IF NOT EXISTS "user" (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    real_name VARCHAR(50) NOT NULL,
    org_id INTEGER NOT NULL REFERENCES organization(id),
    student_number VARCHAR(30),
    id_card VARCHAR(18),
    phone VARCHAR(20),
    email VARCHAR(100),
    status INTEGER DEFAULT 1,
    last_login_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);
CREATE INDEX idx_user_username ON "user"(username);
CREATE INDEX idx_user_org ON "user"(org_id);
CREATE INDEX idx_user_student_number ON "user"(student_number);
CREATE INDEX idx_user_deleted_at ON "user"(deleted_at);

-- 角色表
CREATE TABLE IF NOT EXISTS role (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    code VARCHAR(50) UNIQUE NOT NULL,
    description VARCHAR(200)
);

-- 用户角色表
CREATE TABLE IF NOT EXISTS user_role (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES "user"(id),
    role_id INTEGER NOT NULL REFERENCES role(id),
    org_scope VARCHAR(20) NOT NULL
);
CREATE INDEX idx_user_role_user ON user_role(user_id);
CREATE INDEX idx_user_role_role ON user_role(role_id);

-- 权限表
CREATE TABLE IF NOT EXISTS permission (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    code VARCHAR(100) UNIQUE NOT NULL,
    parent_id INTEGER REFERENCES permission(id),
    type VARCHAR(20) NOT NULL,
    path VARCHAR(200),
    sort_order INTEGER DEFAULT 0
);

-- 角色权限表
CREATE TABLE IF NOT EXISTS role_permission (
    id SERIAL PRIMARY KEY,
    role_id INTEGER NOT NULL REFERENCES role(id),
    permission_id INTEGER NOT NULL REFERENCES permission(id)
);
CREATE INDEX idx_role_permission_role ON role_permission(role_id);

-- 学生档案表
CREATE TABLE IF NOT EXISTS student_profile (
    id SERIAL PRIMARY KEY,
    user_id INTEGER UNIQUE NOT NULL REFERENCES "user"(id),
    political_status VARCHAR(20),
    nationality VARCHAR(20),
    native_place VARCHAR(50),
    admission_date VARCHAR(10),
    graduate_date VARCHAR(10),
    home_address VARCHAR(200),
    guardian_name VARCHAR(50),
    guardian_phone VARCHAR(20)
);

-- 评价维度表
CREATE TABLE IF NOT EXISTS evaluation_dimension (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    sort_order INTEGER DEFAULT 0,
    weight DOUBLE PRECISION DEFAULT 1,
    status INTEGER DEFAULT 1
);

-- 评价指标表（三级指标）
CREATE TABLE IF NOT EXISTS evaluation_indicator (
    id SERIAL PRIMARY KEY,
    dimension_id INTEGER NOT NULL REFERENCES evaluation_dimension(id),
    parent_id INTEGER REFERENCES evaluation_indicator(id),
    name VARCHAR(100) NOT NULL,
    score_max INTEGER NOT NULL,
    description VARCHAR(500),
    status INTEGER DEFAULT 1
);
CREATE INDEX idx_indicator_dimension ON evaluation_indicator(dimension_id);

-- 评价记录表
CREATE TABLE IF NOT EXISTS evaluation_record (
    id SERIAL PRIMARY KEY,
    student_id INTEGER NOT NULL REFERENCES "user"(id),
    indicator_id INTEGER NOT NULL REFERENCES evaluation_indicator(id),
    content TEXT,
    evidence_url VARCHAR(500),
    score INTEGER,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    semester_id INTEGER NOT NULL,
    submit_time TIMESTAMP,
    current_audit_level VARCHAR(20) DEFAULT 'school',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);
CREATE INDEX idx_eval_student ON evaluation_record(student_id);
CREATE INDEX idx_eval_status ON evaluation_record(status);
CREATE INDEX idx_eval_semester ON evaluation_record(semester_id);
CREATE INDEX idx_eval_deleted_at ON evaluation_record(deleted_at);

-- 评价附件表
CREATE TABLE IF NOT EXISTS evaluation_attachment (
    id SERIAL PRIMARY KEY,
    record_id INTEGER NOT NULL REFERENCES evaluation_record(id),
    file_url VARCHAR(500) NOT NULL,
    file_name VARCHAR(200) NOT NULL,
    file_size BIGINT,
    upload_type VARCHAR(20),
    created_at TIMESTAMP DEFAULT NOW()
);
CREATE INDEX idx_attachment_record ON evaluation_attachment(record_id);

-- 审核日志表
CREATE TABLE IF NOT EXISTS evaluation_audit_log (
    id SERIAL PRIMARY KEY,
    record_id INTEGER NOT NULL REFERENCES evaluation_record(id),
    from_level VARCHAR(20),
    to_level VARCHAR(20),
    auditor_id INTEGER NOT NULL REFERENCES "user"(id),
    audit_result VARCHAR(20) NOT NULL,
    audit_comment TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);
CREATE INDEX idx_audit_log_record ON evaluation_audit_log(record_id);

-- 教师评语表
CREATE TABLE IF NOT EXISTS teacher_comment (
    id SERIAL PRIMARY KEY,
    student_id INTEGER NOT NULL REFERENCES "user"(id),
    comment_type VARCHAR(20) NOT NULL,
    content TEXT NOT NULL,
    semester_id INTEGER,
    is_locked BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);
CREATE INDEX idx_comment_student ON teacher_comment(student_id);

-- 毕业评语表
CREATE TABLE IF NOT EXISTS graduate_review (
    id SERIAL PRIMARY KEY,
    student_id INTEGER UNIQUE NOT NULL REFERENCES "user"(id),
    final_text TEXT NOT NULL,
    generated_at TIMESTAMP DEFAULT NOW(),
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    approved_by INTEGER REFERENCES "user"(id),
    approved_at TIMESTAMP
);
CREATE INDEX idx_graduate_student ON graduate_review(student_id);

-- 学期配置表
CREATE TABLE IF NOT EXISTS semester_config (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    start_date VARCHAR(10) NOT NULL,
    end_date VARCHAR(10) NOT NULL,
    is_current BOOLEAN DEFAULT FALSE,
    status INTEGER DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 批量任务表
CREATE TABLE IF NOT EXISTS import_export_task (
    id SERIAL PRIMARY KEY,
    task_type VARCHAR(20) NOT NULL,
    target_type VARCHAR(20) NOT NULL,
    file_url VARCHAR(500),
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    total_count INTEGER DEFAULT 0,
    success_count INTEGER DEFAULT 0,
    fail_count INTEGER DEFAULT 0,
    error_log TEXT,
    created_by INTEGER REFERENCES "user"(id),
    created_at TIMESTAMP DEFAULT NOW()
);

-- 通知公告表
CREATE TABLE IF NOT EXISTS notification (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    target_type VARCHAR(20) NOT NULL,
    target_ids JSON,
    sender_id INTEGER REFERENCES "user"(id),
    send_at TIMESTAMP DEFAULT NOW(),
    status INTEGER DEFAULT 1
);

-- 操作日志表
CREATE TABLE IF NOT EXISTS operation_log (
    id SERIAL PRIMARY KEY,
    user_id INTEGER,
    operation_type VARCHAR(50) NOT NULL,
    target_id INTEGER,
    ip VARCHAR(50),
    user_agent VARCHAR(500),
    request_params TEXT,
    result VARCHAR(20),
    duration_ms INTEGER,
    created_at TIMESTAMP DEFAULT NOW()
);
CREATE INDEX idx_op_log_user ON operation_log(user_id);
CREATE INDEX idx_op_log_created ON operation_log(created_at);

-- 系统配置表
CREATE TABLE IF NOT EXISTS system_config (
    id SERIAL PRIMARY KEY,
    config_key VARCHAR(100) UNIQUE NOT NULL,
    config_value TEXT NOT NULL,
    description VARCHAR(200),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 数据字典表
CREATE TABLE IF NOT EXISTS data_dictionary (
    id SERIAL PRIMARY KEY,
    dict_type VARCHAR(50) NOT NULL,
    dict_key VARCHAR(50) NOT NULL,
    dict_value VARCHAR(200) NOT NULL,
    sort_order INTEGER DEFAULT 0,
    status INTEGER DEFAULT 1
);
CREATE INDEX idx_dict_type ON data_dictionary(dict_type);

-- 插入默认角色
INSERT INTO role (name, code, description) VALUES
('省级管理员', 'province_admin', '全省数据管理'),
('市级管理员', 'city_admin', '全市数据管理'),
('区县级管理员', 'district_admin', '全区数据管理'),
('学校管理员', 'school_admin', '全校数据管理'),
('班主任', 'class_teacher', '班级管理'),
('学生', 'student', '学生用户')
ON CONFLICT (code) DO NOTHING;

-- 插入默认评价维度
INSERT INTO evaluation_dimension (name, sort_order, weight) VALUES
('思想品德', 1, 1.0),
('学业水平', 2, 1.0),
('身心健康', 3, 1.0),
('艺术素养', 4, 1.0),
('社会实践', 5, 1.0)
ON CONFLICT DO NOTHING;

-- 插入默认学期
INSERT INTO semester_config (name, start_date, end_date, is_current) VALUES
('2024-2025学年上学期', '2024-09-01', '2025-01-15', true),
('2024-2025学年下学期', '2025-02-20', '2025-07-10', false),
('2023-2024学年上学期', '2023-09-01', '2024-01-15', false),
('2023-2024学年下学期', '2024-02-20', '2024-07-10', false)
ON CONFLICT DO NOTHING;

-- 插入默认系统配置
INSERT INTO system_config (config_key, config_value, description) VALUES
('system_name', '省级综合素质评价系统', '系统名称'),
('max_upload_size', '10485760', '最大上传文件大小(字节)'),
('audit_flow', 'school,district,city,province', '审核流程'),
('graduate_template', '高中三年，该生凭借活跃的创新思维，实现了学业与综合素养的突破性成长...', '毕业评语模板')
ON CONFLICT (config_key) DO NOTHING;
