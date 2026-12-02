package controller

import (
	"net/http"

	"github.com/huiweihuang/go-scaffold-hw/api"
	"github.com/gin-gonic/gin"
)

type BaseController struct{ api.Controller }

func (ctl *BaseController) OkData(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"code": http.StatusOK, "msg": "success", "data": data})
}

func (ctl *BaseController) Fail(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	c.JSON(status, gin.H{"code": status, "msg": err.Error(), "data": nil})
}
