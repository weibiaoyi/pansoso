# 盘搜搜 v2 冒烟测试（PowerShell 5）
$ErrorActionPreference = 'Stop'
$base = 'http://localhost:3561'
$fail = 0

function Check($name, $cond) {
    if ($cond) { Write-Output "PASS  $name" }
    else { Write-Output "FAIL  $name"; $script:fail++ }
}

# PS5 默认把中文表单编码成 '?'，这里显式做 UTF-8 百分号编码
function Enc($hash) {
    ($hash.Keys | ForEach-Object { "$_=" + [uri]::EscapeDataString($hash[$_]) }) -join '&'
}

# 1. 基础页面
$r = Invoke-WebRequest "$base/" -UseBasicParsing
Check "首页 200" ($r.StatusCode -eq 200)
Check "首页无后台登录链接" ($r.Content -notmatch '/admin/login')
Check "首页有前台登录/注册" ($r.Content -match '/login' -and $r.Content -match '/register')
Check "首页有主题切换按钮" ($r.Content -match 'themeToggle')

$r = Invoke-WebRequest "$base/doc/1.html" -UseBasicParsing
Check "详情页 200" ($r.StatusCode -eq 200)
Check "详情页-网盘类型徽章" ($r.Content -match '夸克网盘')
Check "详情页-文件清单" ($r.Content -match '易蓓-睡前默写-初中物理.pdf')
Check "详情页-资源大小" ($r.Content -match '55.6MB')
Check "详情页-分享用户" ($r.Content -match '橘子\*')
Check "详情页-元信息" ($r.Content -match '入库时间')
Check "详情页-安全提醒" ($r.Content -match '安全提醒')
Check "详情页-最新资源侧栏" ($r.Content -match '最新资源')
Check "详情页-二维码容器" ($r.Content -match 'id="qrcode"')
Check "详情页-反馈区(未登录)" ($r.Content -match '登录后反馈')

$r = Invoke-WebRequest "$base/login" -UseBasicParsing
Check "登录页 200" ($r.StatusCode -eq 200)
$r = Invoke-WebRequest "$base/register" -UseBasicParsing
Check "注册页 200" ($r.StatusCode -eq 200)

# 未登录访问受保护页 → 302 到 /login
$r = Invoke-WebRequest "$base/favorites" -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue
Check "未登录访问收藏→跳登录" ($r.StatusCode -eq 302 -and $r.Headers.Location -match '/login')

# /admin → 302 到 /admin/login
$r = Invoke-WebRequest "$base/admin" -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue
Check "/admin 入口跳转登录页" ($r.StatusCode -eq 302 -and $r.Headers.Location -match '/admin/login')

# 2. 注册流程
$u = "testuser$(Get-Random -Maximum 9999)"
$body = "username=$u&password=pass123&password2=pass123"
$r = Invoke-WebRequest "$base/register" -Method Post -Body $body -ContentType 'application/x-www-form-urlencoded' -SessionVariable ws -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue
Check "注册成功(302)" ($r.StatusCode -eq 302)
$homeHtml = Invoke-WebRequest "$base/" -WebSession $ws -UseBasicParsing
Check "注册后自动登录(header 显示用户名)" ($homeHtml.Content -match [regex]::Escape($u))
Check "登录后 header 有收藏/投稿入口" ($homeHtml.Content -match '/favorites' -and $homeHtml.Content -match '/submit')

# 3. 收藏流程
$r = Invoke-WebRequest "$base/favorite/1" -Method Post -WebSession $ws -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue
Check "收藏操作(302)" ($r.StatusCode -eq 302)
$detail = Invoke-WebRequest "$base/doc/1.html" -WebSession $ws -UseBasicParsing
Check "详情页显示已收藏" ($detail.Content -match '已收藏')
$fav = Invoke-WebRequest "$base/favorites" -WebSession $ws -UseBasicParsing
Check "我的收藏页含资源" ($fav.Content -match '万唯情境题')

# 4. 反馈流程
$body = Enc @{ resource_id = '1'; type = '1'; note = '链接打不开了' }
$r = Invoke-WebRequest "$base/feedback" -Method Post -Body $body -ContentType 'application/x-www-form-urlencoded' -WebSession $ws -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue
Check "反馈提交(302 回详情页)" ($r.StatusCode -eq 302 -and $r.Headers.Location -match 'fbok=1')

# 5. 投稿流程（标题带随机后缀，保证可重复运行）
$testTitle = "测试投稿资源-初中数学卷-$(Get-Random -Maximum 99999)"
$body = Enc @{ title = $testTitle; link_url = "https://pan.quark.cn/s/testsubmit$(Get-Random -Maximum 9999)"; link_code = 'ab12'; category_id = '2'; summary = '测试投稿的简介' }
$r = Invoke-WebRequest "$base/submit" -Method Post -Body $body -ContentType 'application/x-www-form-urlencoded' -WebSession $ws -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue
Check "投稿提交(302 ok=1)" ($r.StatusCode -eq 302 -and $r.Headers.Location -match 'ok=1')

# 6. 后台：登录 + 待审核 + 通过 + 反馈处理
$r = Invoke-WebRequest "$base/admin/login" -Method Post -Body "username=admin&password=admin123" -ContentType 'application/x-www-form-urlencoded' -SessionVariable adm -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue
Check "管理员登录(302)" ($r.StatusCode -eq 302)
$pend = Invoke-WebRequest "$base/admin/resources?status=2" -WebSession $adm -UseBasicParsing
Check "后台有待审核资源" ($pend.Content -match [regex]::Escape($testTitle))
$fb = Invoke-WebRequest "$base/admin/feedback" -WebSession $adm -UseBasicParsing
Check "后台反馈列表含反馈" ($fb.Content -match '链接打不开了')

# 找到待审核资源 ID 并通过（定位本条投稿所在行）
if ($pend.Content -match ('/admin/resources/status/(\d+)"[^\n]*' + [regex]::Escape($testTitle)) -or $pend.Content -match [regex]::Escape($testTitle)) {
    # 从标题链接提取资源 ID
    if ($pend.Content -match ('href="/doc/(\d+)\.html"[^>]*>' + [regex]::Escape($testTitle))) {
        $rid = $Matches[1]
        $r = Invoke-WebRequest "$base/admin/resources/status/$rid" -Method Post -Body "status=1" -ContentType 'application/x-www-form-urlencoded' -WebSession $adm -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue
        Check "投稿审核通过(302)" ($r.StatusCode -eq 302)
        $pub = Invoke-WebRequest "$base/doc/$rid.html" -UseBasicParsing
        Check "通过后详情页可访问" ($pub.StatusCode -eq 200 -and $pub.Content -match [regex]::Escape($testTitle))
    } else {
        Check "找到待审核资源 ID" $false
    }
} else {
    Check "找到待审核资源 ID" $false
}

if ($fb.Content -match '/admin/feedback/resolve/(\d+)"') {
    $fid = $Matches[1]
    $r = Invoke-WebRequest "$base/admin/feedback/resolve/$fid" -Method Post -WebSession $adm -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue
    Check "反馈标记已处理(302)" ($r.StatusCode -eq 302)
}

# 7. 重复投稿被拒（预期 400）
$body = Enc @{ title = $testTitle; link_url = 'https://pan.quark.cn/s/testsubmit-dup'; link_code = ''; category_id = '2'; summary = '' }
$dupOk = $false
try {
    $null = Invoke-WebRequest "$base/submit" -Method Post -Body $body -ContentType 'application/x-www-form-urlencoded' -WebSession $ws -UseBasicParsing
} catch {
    $resp = $_.Exception.Response
    if ($resp -and $resp.StatusCode.value__ -eq 400) {
        $sr = New-Object IO.StreamReader($resp.GetResponseStream(), [Text.Encoding]::UTF8)
        $dupOk = $sr.ReadToEnd() -match '已存在'
    }
}
Check "重复标题投稿被拒(400)" $dupOk

Write-Output "-----"
if ($fail -eq 0) { Write-Output "全部通过" } else { Write-Output "$fail 项失败" }
