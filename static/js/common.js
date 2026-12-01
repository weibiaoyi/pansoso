/* 盘搜搜 · 前端交互：主题切换 / 复制链接 / 分享 / 二维码 */
(function () {
  'use strict';

  // ---- 主题切换（亮/暗），记忆在 localStorage ----
  var themeBtn = document.getElementById('themeToggle');
  if (themeBtn) {
    themeBtn.addEventListener('click', function () {
      var root = document.documentElement;
      var toDark = root.getAttribute('data-theme') !== 'dark';
      if (toDark) root.setAttribute('data-theme', 'dark');
      else root.removeAttribute('data-theme');
      try { localStorage.setItem('pansoso-theme', toDark ? 'dark' : 'light'); } catch (e) { /* 隐私模式忽略 */ }
    });
  }

  // ---- 详情页操作区 ----
  var dl = document.getElementById('panLink');
  if (dl) {
    var link = dl.getAttribute('data-link') || '';
    var code = dl.getAttribute('data-code') || '';

    var copyBtn = dl.querySelector('.js-copy');
    if (copyBtn) {
      copyBtn.addEventListener('click', function () {
        copyText(link + (code ? ' 提取码：' + code : ''), copyBtn, '已复制');
        // 转存打点：复制链接即记一次转存（失败静默，不影响复制）
        var rid = dl.getAttribute('data-id') || '';
        if (rid) {
          try {
            if (navigator.sendBeacon) navigator.sendBeacon('/api/transfer/' + rid);
            else fetch('/api/transfer/' + rid, { method: 'POST', keepalive: true });
          } catch (e) { /* 忽略 */ }
        }
      });
    }

    var shareBtn = dl.querySelector('.js-share');
    if (shareBtn) {
      shareBtn.addEventListener('click', function () {
        copyText(location.href, shareBtn, '链接已复制');
      });
    }

    // 二维码（本地生成，无外部依赖）
    var qrBox = document.getElementById('qrcode');
    if (qrBox && typeof qrcode === 'function') {
      try {
        var qr = qrcode(0, 'M');
        qr.addData(link);
        qr.make();
        qrBox.innerHTML = qr.createSvgTag({ cellSize: 3, margin: 1 });
      } catch (e) {
        qrBox.parentNode.style.display = 'none';
      }
    }
  }

  // ---- 剪贴板（新 API 优先，降级 execCommand） ----
  function copyText(text, btn, okMsg) {
    var old = btn.textContent;
    function done() {
      btn.textContent = okMsg;
      setTimeout(function () { btn.textContent = old; }, 1600);
    }
    function fallback() {
      var ta = document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      try { document.execCommand('copy'); done(); } catch (e) { /* 忽略 */ }
      document.body.removeChild(ta);
    }
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(done, fallback);
    } else {
      fallback();
    }
  }
})();
