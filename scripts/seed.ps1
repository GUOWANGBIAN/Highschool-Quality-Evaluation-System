# 种子数据脚本 (PowerShell)
param([string]$ApiUrl = "http://localhost:8080")

Write-Host "正在初始化测试数据..." -ForegroundColor Cyan
Write-Host "API 地址: $ApiUrl" -ForegroundColor Gray

function Register-User($username, $password, $roleCode, $realName, $orgId, $studentNumber = "") {
    Write-Host "注册: $realName ($username)" -ForegroundColor Yellow
    $body = @{
        username = $username
        password = $password
        role_code = $roleCode
        real_name = $realName
        org_id = $orgId
    }
    if ($studentNumber) { $body.student_number = $studentNumber }
    try {
        Invoke-RestMethod -Uri "$ApiUrl/api/register" -Method Post -ContentType "application/json" -Body ($body | ConvertTo-Json) | Out-Null
    } catch {
        Write-Host "  注册失败: $($_.Exception.Message)" -ForegroundColor Red
    }
}

Register-User "admin" "123456" "province_admin" "省级管理员" 1
Register-User "city_admin" "123456" "city_admin" "市级管理员" 2
Register-User "district_admin" "123456" "district_admin" "区县管理员" 4
Register-User "school_admin" "123456" "school_admin" "张校长" 6
Register-User "teacher" "123456" "class_teacher" "李老师" 10

for ($i = 1; $i -le 5; $i++) {
    Register-User "student00$i" "123456" "student" "学生$i" 10 "2024000$i"
}

Write-Host ""
Write-Host "测试数据初始化完成！" -ForegroundColor Green
Write-Host ""
Write-Host "测试账号:" -ForegroundColor Cyan
Write-Host "  省级管理员: admin / 123456"
Write-Host "  市级管理员: city_admin / 123456"
Write-Host "  区县管理员: district_admin / 123456"
Write-Host "  学校管理员: school_admin / 123456"
Write-Host "  班主任: teacher / 123456"
Write-Host "  学生: student001-005 / 123456"
