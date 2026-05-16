#!/bin/bash
# 种子数据脚本
API_URL="${1:-http://localhost:8080}"

echo "正在初始化测试数据..."
echo "API 地址: $API_URL"

# 注册省级管理员
echo "注册: 省级管理员"
curl -s -X POST "$API_URL/api/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"123456","role_code":"province_admin","real_name":"省级管理员","org_id":1}' > /dev/null

# 注册市级管理员
echo "注册: 市级管理员"
curl -s -X POST "$API_URL/api/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"city_admin","password":"123456","role_code":"city_admin","real_name":"市级管理员","org_id":2}' > /dev/null

# 注册区县管理员
echo "注册: 区县管理员"
curl -s -X POST "$API_URL/api/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"district_admin","password":"123456","role_code":"district_admin","real_name":"区县管理员","org_id":4}' > /dev/null

# 注册学校管理员
echo "注册: 学校管理员"
curl -s -X POST "$API_URL/api/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"school_admin","password":"123456","role_code":"school_admin","real_name":"张校长","org_id":6}' > /dev/null

# 注册班主任
echo "注册: 班主任"
curl -s -X POST "$API_URL/api/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"teacher","password":"123456","role_code":"class_teacher","real_name":"李老师","org_id":10}' > /dev/null

# 注册学生
for i in 1 2 3 4 5; do
  name="学生$i"
  echo "注册: $name"
  curl -s -X POST "$API_URL/api/register" \
    -H "Content-Type: application/json" \
    -d "{\"username\":\"student00$i\",\"password\":\"123456\",\"role_code\":\"student\",\"real_name\":\"$name\",\"org_id\":10,\"student_number\":\"2024000$i\"}" > /dev/null
done

echo ""
echo "测试数据初始化完成！"
echo ""
echo "测试账号:"
echo "  省级管理员: admin / 123456"
echo "  市级管理员: city_admin / 123456"
echo "  区县管理员: district_admin / 123456"
echo "  学校管理员: school_admin / 123456"
echo "  班主任: teacher / 123456"
echo "  学生: student001-005 / 123456"
