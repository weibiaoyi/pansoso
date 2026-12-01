package handler

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/service"
)

const ingestMaxItems = 100

// Ingest 爬虫数据提交：token 鉴权（生产再叠加 IP 白名单）+ 幂等去重入库
func (a *App) Ingest(c *gin.Context) {
	if !a.checkToken(c) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var body struct {
		Items []model.IngestItem `json:"items"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}
	if len(body.Items) == 0 || len(body.Items) > ingestMaxItems {
		c.JSON(http.StatusBadRequest, gin.H{"error": "items 数量须在 1~100 之间"})
		return
	}
	results, summary := service.Ingest(body.Items)
	c.JSON(http.StatusOK, gin.H{"summary": summary, "results": results})
}

// LinkStatus 死链状态回写（探测在爬虫侧，本站只落库并清缓存）
func (a *App) LinkStatus(c *gin.Context) {
	if !a.checkToken(c) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var body struct {
		Items []service.LinkStatusItem `json:"items"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}
	updated, err := service.LinkStatus(body.Items)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": updated})
}

func (a *App) checkToken(c *gin.Context) bool {
	tok := c.GetHeader("X-Token")
	return tok != "" && subtle.ConstantTimeCompare([]byte(tok), []byte(a.cfg.IngestToken)) == 1
}
