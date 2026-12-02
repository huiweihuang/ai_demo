package router

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/huiweihuang/ai_demo/config"
	ai "github.com/huiweihuang/ai_demo/internal/api"
)

func init() {
	GroupRouterRegisterModule(GroupRouterRegister{GroupPrefix: "", GroupFunc: setupBaseRouter})
}

func setupBaseRouter(group *gin.RouterGroup) {
	group.GET("/healthz", func(c *gin.Context) {
		provider := ""
		if ai.Default != nil && ai.Default.Agent != nil {
			provider = ai.Default.Agent.ProviderName()
		}
		c.JSON(http.StatusOK, gin.H{"code": http.StatusOK, "msg": "success", "data": gin.H{"status": "ok", "provider": provider, "time": time.Now().UTC()}})
	})
	group.GET("/", func(c *gin.Context) {
		c.File(filepath.Join(config.Conf.AI.WebDir, "index.html"))
	})
	group.StaticFS("/web", http.Dir(config.Conf.AI.WebDir))
}
