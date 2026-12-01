# ================================================================
# 盘搜搜一键发布脚本（Windows PowerShell 5+）
#
# 用法（在项目根目录 pansoso\ 下执行）:
#   .\deploy\deploy.ps1 local              本地启动（go run，Ctrl+C 停止）
#   .\deploy\deploy.ps1 build              仅打包：编译 linux 二进制，不上传服务器
#   .\deploy\deploy.ps1 prod              发布线上：编译 -> 上传 -> 替换 -> 重启 -> 验证
#   .\deploy\deploy.ps1 prod -ShowEnv     只打印需要抄到 1Panel 运行环境的环境变量
#   .\deploy\deploy.ps1 prod -SkipBuild    跳过编译，直接上传上次产物
# 双击入口：deploy\打包上线.bat（=build）、deploy\本地启动.bat（=local）
#
# 首次使用（一次性）:
#   1. 编辑 deploy\env.prod.ps1，填好所有带 ★ 的位置（服务器IP、MySQL密码等）
#   2. 保证本机 ssh 能登录服务器（建议配置免密登录）
#   3. 服务器上已建好 /opt/apps/pansoso 目录，1Panel 已创建 Go 运行环境
#   4. 先执行 .\deploy\deploy.ps1 prod -ShowEnv，把环境变量抄到 1Panel 面板
# ================================================================

param(
    [Parameter(Position=0)] [ValidateSet('local','build','prod')] [string]$EnvName = 'prod',
    [switch]$ShowEnv,
    [switch]$SkipBuild
)

$ErrorActionPreference = 'Stop'
$projRoot = Split-Path -Parent $PSScriptRoot

# 加载对应环境配置（build 模式复用 prod 的服务器架构配置）
if ($EnvName -eq 'build') {
    . (Join-Path $PSScriptRoot "env.prod.ps1")
} else {
    . (Join-Path $PSScriptRoot ("env." + $EnvName + ".ps1"))
}

# ---------------- 本地运行 ----------------
if ($EnvName -eq 'local') {
    foreach ($k in $AppVars.Keys) { Set-Item -Path ("Env:" + $k) -Value $AppVars[$k] }
    Write-Host ("==> 本地启动 http://localhost:" + $AppPort + "  (Ctrl+C 停止)") -ForegroundColor Cyan
    Push-Location $projRoot
    try { go run . } finally { Pop-Location }
    exit $LASTEXITCODE
}

# ---------------- 仅打包（本地编译 Linux 二进制，不碰服务器）----------------
if ($EnvName -eq 'build') {
    Write-Host ("==> [1/1] 编译 linux/" + $TargetArch + "（仅打包，不上传）...") -ForegroundColor Cyan
    Push-Location $projRoot
    try {
        $env:CGO_ENABLED = '0'
        $env:GOOS = 'linux'
        $env:GOARCH = $TargetArch
        go build -ldflags "-s -w" -o $BinaryName .
        if ($LASTEXITCODE -ne 0) { throw "编译失败" }
    } finally {
        Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
        Pop-Location
    }
    $out = Get-Item (Join-Path $projRoot $BinaryName)
    Write-Host ("OK 打包完成: " + $out.FullName + "  (" + [math]::Round($out.Length/1MB,1) + " MB)") -ForegroundColor Green
    Write-Host "上传到服务器 /opt/apps/pansoso/ 并 chmod 755，然后在 1Panel 重启运行环境即可"
    exit 0
}

# ---------------- 线上发布 ----------------
if (-not (Get-Command ssh -ErrorAction SilentlyContinue)) {
    throw "本机没有 ssh/scp 命令：控制面板 -> 应用 -> 可选功能 -> 安装 OpenSSH 客户端"
}

if ($ShowEnv) {
    Write-Host ""
    Write-Host "把下面这些环境变量填到 1Panel【网站】->【运行环境】-> 你的 Go 环境（创建或编辑时）：" -ForegroundColor Cyan
    Write-Host ""
    foreach ($k in $AppVars.Keys) {
        Write-Host ("  {0,-22} = {1}" -f $k, $AppVars[$k])
    }
    Write-Host ""
    exit 0
}

$remote     = $SshUser + "@" + $ServerHost
$binLocal   = Join-Path $projRoot $BinaryName
$remotePath = $DeployDir + "/" + $BinaryName

# [1/4] 编译 linux 静态二进制
if (-not $SkipBuild) {
    Write-Host ("==> [1/4] 编译 linux/" + $TargetArch + " ...") -ForegroundColor Cyan
    Push-Location $projRoot
    try {
        $env:CGO_ENABLED = '0'
        $env:GOOS = 'linux'
        $env:GOARCH = $TargetArch
        go build -ldflags "-s -w" -o $BinaryName .
        if ($LASTEXITCODE -ne 0) { throw "编译失败" }
    } finally {
        Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
        Pop-Location
    }
    Write-Host ("    产物: " + $binLocal)
} elseif (-not (Test-Path $binLocal)) {
    throw ("找不到 " + $binLocal + "，去掉 -SkipBuild 先编译一次")
}

# [2/4] 上传（先确保远程目录存在，传成 .new 临时名）
Write-Host ("==> [2/4] 上传到 " + $remote + " ...") -ForegroundColor Cyan
ssh -p $SshPort $remote ("mkdir -p " + $DeployDir)
scp -P $SshPort $binLocal ($remote + ":" + $remotePath + ".new")
if ($LASTEXITCODE -ne 0) { throw "上传失败：确认 SSH 能登录服务器（建议配免密）" }

# [3/4] 备份旧版本 -> 替换 -> 赋权 -> 重启
Write-Host "==> [3/4] 替换二进制并重启服务 ..." -ForegroundColor Cyan
$remoteCmd = "[ -f $remotePath ] && mv -f $remotePath $remotePath.bak; " +
             "mv -f $remotePath.new $remotePath && chmod 755 $remotePath && " +
             "$RestartCmd"
ssh -p $SshPort $remote $remoteCmd
if ($LASTEXITCODE -ne 0) { throw "远程执行失败：检查 env.prod.ps1 的 RestartCmd（可在服务器跑 supervisorctl status 确认程序名）" }

# [4/4] 健康检查（在服务器上 curl 内网端口）
Write-Host ("==> [4/4] 健康检查 http://127.0.0.1:" + $AppPort + " ...") -ForegroundColor Cyan
$ok = $false
foreach ($i in 1..3) {
    Start-Sleep -Seconds 2
    $code = ssh -p $SshPort $remote "curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:$AppPort/"
    if ("$code" -eq '200') { $ok = $true; break }
    Write-Host ("    第 " + $i + " 次探测返回: '" + $code + "'，重试...")
}
if ($ok) {
    Write-Host ("OK 发布成功，旧版本已备份为 " + $BinaryName + ".bak") -ForegroundColor Green
} else {
    Write-Warning "未探测到 HTTP 200：去 1Panel 运行环境【日志】看启动输出（常见原因：数据库连不上、端口被占）"
}
