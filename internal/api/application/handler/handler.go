package handler

import (
	"net/http"
	"voice/writer/internal/api/application/controller"
	"voice/writer/internal/api/application/model"

	"github.com/gin-gonic/gin"
)

type HttpHandler struct {
	ctrl controller.IController
}

func NewHttpHandler(ctrl controller.IController) *HttpHandler {
	return &HttpHandler{
		ctrl: ctrl,
	}
}

func (h *HttpHandler) Generate(c *gin.Context) {
	var input *model.GenerateCommand
	if err := c.ShouldBindQuery(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	uuid, err := h.ctrl.Generate("aa", nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"uuid": uuid})
}

func (h *HttpHandler) GetPresign(c *gin.Context) {
	panic("not implemented")
}
