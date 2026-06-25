package main

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed ui/login.html
var loginHTML embed.FS

// serveLoginPage 提供根路径登录页面
func serveLoginPage(c *gin.Context) {
	data, err := fs.ReadFile(loginHTML, "ui/login.html")
	if err != nil {
		c.String(http.StatusInternalServerError, "页面加载失败")
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}
