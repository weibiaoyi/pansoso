# ================================================================
# 屏蔽词功能上线迁移脚本（v3：banned_word 表）
#
# 用法（在项目根目录 pansoso\ 下执行）:
#   .\deploy\migrate_v3.ps1              执行迁移（幂等，可重复运行）
#   .\deploy\migrate_v3.ps1 -VerifyOnly  只验证表是否已存在，不改库
#   .\deploy\migrate_v3.ps1 -DryRun      只打印将要执行的远端命令，不连服务器
#
# 执行顺序：先跑本脚本建表，再用 deploy\打包上线.bat 发布新版二进制。
# （新代码查不到表时功能自动降级为不拦截，不会影响线上搜索）
#
# 原理：生产 MySQL 是 1Panel 的 Docker 容器，本机连不通，
#       所以经 SSH 上传 SQL 后用 docker exec 在容器内执行。
#       容器名取 env.prod.ps1 的 $DbHost；找不到时按 mysql 关键字自动探测。
# ================================================================

param(
    [switch]$VerifyOnly,
    [switch]$DryRun
)

$ErrorActionPreference = 'Stop'
$OutputEncoding = [System.Text.UTF8Encoding]::new($false)
$projRoot = Split-Path -Parent $PSScriptRoot
. (Join-Path $PSScriptRoot "env.prod.ps1")

$sqlSrc = Join-Path $projRoot "sql\migrate_v3.sql"
if (-not (Test-Path $sqlSrc)) { throw "找不到 $sqlSrc" }
if ($DbPassword.Contains("'")) { throw "DbPassword 含单引号，无法安全注入远端脚本；请改密码或手工执行 $sqlSrc" }

# ---- 生成本次要执行的远端 bash（MODE 在生成时固化）----
$mode = if ($VerifyOnly) { 'verify' } else { 'apply' }
$bash = @"
set -e
C='$DbHost'
if ! docker ps --format '{{.Names}}' | grep -qx "`$C"; then
  C=`$(docker ps --format '{{.Names}}' | grep -i mysql | head -n 1)
fi
if [ -z "`$C" ]; then echo '!! 未找到 MySQL 容器，确认 1Panel MySQL 正在运行'; exit 1; fi
echo "==> MySQL 容器: `$C"
if [ "$mode" = "verify" ]; then
  N=`$(docker exec -e MYSQL_PWD='$DbPassword' "`$C" mysql -uroot -N -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='$DbName' AND table_name='banned_word';")
  if [ "`$N" = "1" ]; then echo "OK: $DbName.banned_word 已存在，无需迁移"; else echo "!! $DbName.banned_word 不存在（尚未执行迁移）"; exit 2; fi
  exit 0
fi
echo "==> 执行 migrate_v3.sql（CREATE TABLE IF NOT EXISTS，幂等可重跑）..."
docker exec -i -e MYSQL_PWD='$DbPassword' "`$C" mysql -uroot --default-character-set=utf8mb4 "$DbName" < /tmp/migrate_v3.sql
N=`$(docker exec -e MYSQL_PWD='$DbPassword' "`$C" mysql -uroot -N -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='$DbName' AND table_name='banned_word';")
if [ "`$N" != "1" ]; then echo '!! 迁移后仍未见 banned_word 表'; exit 2; fi
echo "==> 验证表结构:"
docker exec -e MYSQL_PWD='$DbPassword' "`$C" mysql -uroot -e "USE $DbName; SHOW CREATE TABLE banned_word\G" | sed -n '1,12p'
rm -f /tmp/migrate_v3.sql /tmp/pansoso_migrate_v3.sh
echo "OK: 迁移完成"
"@

# 落地为临时脚本（LF 行尾，避免 CRLF 干扰 bash）
$tmpSh = Join-Path $env:TEMP "pansoso_migrate_v3.sh"
[System.IO.File]::WriteAllText($tmpSh, ($bash -replace "`r`n", "`n"), [System.Text.UTF8Encoding]::new($false))

if ($DryRun) {
    Write-Host "==> DryRun：将上传 $sqlSrc 与以下远端脚本并执行（本次仅打印）：" -ForegroundColor Cyan
    Write-Host "------------------------------------------------------------"
    Get-Content $tmpSh -Encoding UTF8
    Write-Host "------------------------------------------------------------"
    Remove-Item $tmpSh -ErrorAction SilentlyContinue
    exit 0
}

if (-not (Get-Command ssh -ErrorAction SilentlyContinue)) {
    throw "本机没有 ssh/scp 命令：控制面板 -> 应用 -> 可选功能 -> 安装 OpenSSH 客户端"
}
$remote = "$SshUser@$ServerHost"

# [1/3] 上传 SQL 与迁移脚本
Write-Host "==> [1/3] 上传迁移文件到 $remote ..." -ForegroundColor Cyan
scp -P $SshPort $sqlSrc ($remote + ":/tmp/migrate_v3.sql")
if ($LASTEXITCODE -ne 0) { throw "上传失败：确认 SSH 能登录服务器（建议配免密）" }
scp -P $SshPort $tmpSh ($remote + ":/tmp/pansoso_migrate_v3.sh")
if ($LASTEXITCODE -ne 0) { throw "上传失败" }

# [2/3] 远端执行
Write-Host ("==> [2/3] 执行迁移（模式：" + $mode + "）...") -ForegroundColor Cyan
ssh -p $SshPort $remote "bash /tmp/pansoso_migrate_v3.sh"
$code = $LASTEXITCODE

# [3/3] 清理临时文件
Remove-Item $tmpSh -ErrorAction SilentlyContinue
ssh -p $SshPort $remote "rm -f /tmp/migrate_v3.sql /tmp/pansoso_migrate_v3.sh" | Out-Null

if ($code -eq 0) {
    if ($VerifyOnly) {
        Write-Host "OK 表已存在，直接发布新版二进制即可（deploy\打包上线.bat）" -ForegroundColor Green
    } else {
        Write-Host "OK 迁移完成。接下来运行 deploy\打包上线.bat 发布新版二进制" -ForegroundColor Green
    }
} else {
    Write-Warning "未成功：常见原因是 docker 里找不到 MySQL 容器或密码不对；也可在 1Panel【数据库】界面手工执行 sql/migrate_v3.sql"
}
exit $code
