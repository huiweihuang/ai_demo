package app

import (
	"context"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/gin-gonic/gin"
	"github.com/huiweihuang/ai_demo/app/module/middleware"
	"github.com/huiweihuang/ai_demo/app/module/router"
	_ "github.com/huiweihuang/ai_demo/app/module/router/v1"
	ai "github.com/huiweihuang/ai_demo/internal/api"
	"github.com/huiweihuang/ai_demo/internal/repository"
)

type Application struct{}

func (Application) BeforeStart() error { return nil }
func (Application) BeforeStop() error  { return nil }
func (Application) AfterStop() error   { ai.Close(); repository.Close(); return nil }

func (Application) AfterStart() error {
	ctx := context.Background()
	if err := repository.InitRepo(ctx); err != nil {
		return err
	}
	if err := ai.InitServices(ctx); err != nil {
		return err
	}
	log.WithContext(ctx).Infof("ai_demo initialized")
	return nil
}

func (Application) LoadRouter(engine *gin.Engine) {
	engine.Use(middleware.Cors())
	for _, reg := range router.RegsRouter {
		reg.GroupFunc(engine.Group(reg.GroupPrefix))
	}
}
