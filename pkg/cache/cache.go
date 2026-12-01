package cache

import (
	"strings"
	"time"

	gocache "github.com/patrickmn/go-cache"
)

// 纯内存缓存：无额外进程开销，缓存粒度为数据结构体（非渲染后 HTML）
var c = gocache.New(10*time.Minute, 30*time.Minute)

func Get(key string) (any, bool)             { return c.Get(key) }
func Set(key string, v any, d time.Duration) { c.Set(key, v, d) }
func Delete(key string)                      { c.Delete(key) }

// DeletePrefix 批量失效同前缀键（后台改标签后清 tags_top:* / tags_page:* 这类带参数键）
func DeletePrefix(prefix string) {
	for k := range c.Items() {
		if strings.HasPrefix(k, prefix) {
			c.Delete(k)
		}
	}
}
