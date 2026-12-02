package v1

import (
	"fmt"
	"io"

	"github.com/gin-gonic/gin"
	base "github.com/huiweihuang/ai_demo/app/module/api/controller"
	ai "github.com/huiweihuang/ai_demo/internal/api"
	"github.com/huiweihuang/ai_demo/internal/domain"
)

type ApiController struct{ base.BaseController }

type evalRequest struct {
	Cases []domain.EvalCase `json:"cases"`
}

func (ctl ApiController) Eval(c *gin.Context) {
	ctl.Init(c)
	req := evalRequest{}
	if err := c.ShouldBindJSON(&req); err != nil && err != io.EOF {
		ctl.Fail(c, fmt.Errorf("invalid request body"))
		return
	}
	ctl.OkData(c, ai.RunEval(c.Request.Context(), req.Cases))
}

func (ctl ApiController) EvalCases(c *gin.Context) {
	ctl.Init(c)
	ctl.OkData(c, map[string]any{"cases": ai.EvalCases()})
}
