package v1

import (
	"github.com/gin-gonic/gin"
	controller "github.com/huiweihuang/ai_demo/app/module/api/controller/v1"
	"github.com/huiweihuang/ai_demo/app/module/middleware"
	"github.com/huiweihuang/ai_demo/app/module/router"
	"github.com/huiweihuang/ai_demo/config"
)

func init() {
	router.GroupRouterRegisterModule(router.GroupRouterRegister{GroupPrefix: "v1", GroupFunc: Register})
}

func Register(group *gin.RouterGroup) {
	appCtl := controller.AppController{}
	app := group.Group("/app")
	app.POST("/chat/stream", middleware.Limiter("chat_stream", config.Conf.Limits.ChatQPS, config.Conf.Limits.ChatBurst), appCtl.ChatStream)
	app.POST("/jobs", middleware.Limiter("create_job", config.Conf.Limits.JobsQPS, config.Conf.Limits.JobsBurst), appCtl.CreateJob)
	app.GET("/jobs/:id", middleware.Limiter("get_job", config.Conf.Limits.DefaultQPS, config.Conf.Limits.DefaultBurst), appCtl.GetJob)
	app.GET("/knowledge", middleware.Limiter("knowledge", config.Conf.Limits.DefaultQPS, config.Conf.Limits.DefaultBurst), appCtl.Knowledge)
	app.GET("/traces/:id", middleware.Limiter("get_trace", config.Conf.Limits.DefaultQPS, config.Conf.Limits.DefaultBurst), appCtl.Trace)
	apiCtl := controller.ApiController{}
	api := group.Group("/api")
	api.POST("/eval", middleware.Limiter("run_eval", config.Conf.Limits.EvalQPS, config.Conf.Limits.EvalBurst), apiCtl.Eval)
	api.GET("/eval/cases", middleware.Limiter("eval_cases", config.Conf.Limits.DefaultQPS, config.Conf.Limits.DefaultBurst), apiCtl.EvalCases)
}
