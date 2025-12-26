package handler

import "github.com/gin-gonic/gin"

type IHandler interface {
	Generate(c *gin.Context)
	GetPresign(c *gin.Context)
}
