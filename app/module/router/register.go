package router

import "github.com/gin-gonic/gin"

type GroupRouterRegister struct {
	GroupPrefix string
	GroupFunc   func(*gin.RouterGroup)
}

var RegsRouter []GroupRouterRegister

func GroupRouterRegisterModule(r GroupRouterRegister) { RegsRouter = append(RegsRouter, r) }
