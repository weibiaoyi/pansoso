package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"pansoso/pkg/captcha"
)

// CaptchaNew 发放滑块验证码挑战：返回 id 与拼图块纵坐标 y（答案 x 只存服务端）
func (a *App) CaptchaNew(c *gin.Context) {
	id, y, ok := captcha.New()
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "captcha unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "y": y})
}

// CaptchaBG 背景图（含缺口）
func (a *App) CaptchaBG(c *gin.Context) { a.captchaImg(c, false) }

// CaptchaPiece 拼图块图（透明背景）
func (a *App) CaptchaPiece(c *gin.Context) { a.captchaImg(c, true) }

func (a *App) captchaImg(c *gin.Context, piece bool) {
	c.Header("Cache-Control", "no-store") // 挑战一次性资产，禁止缓存复用
	buf, ok := captcha.Image(strings.TrimSpace(c.Query("id")), piece)
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	c.Data(http.StatusOK, "image/png", buf)
}
