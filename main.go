package main

import (
	"fmt"
	"log"

	"example.com/m/gindoc"
	"example.com/m/handler"
	"example.com/m/router"
	"github.com/gin-gonic/gin"
)

// swagger配置
func SwaggerConfig(context *gin.Context) {
	context.JSON(200, gin.H{
		"configUrl":         "/swagger/swagger.json",
		"oauth2RedirectUrl": "",
		"url":               "/swagger/swagger.json",
		"validatorUrl":      "",
	})
}

func main() {
	r := gin.Default()
	r.Static("doc", "./static/knife")

	//添加swagger路由
	r.GET("/v3/api-docs/swagger-config", SwaggerConfig)
	r.Static("swagger", "./docs")

	registry := router.NewRouteRegistry(r)

	// 根级中间件
	registry.Use(gin.Logger(), gin.Recovery())

	// 创建分组
	apiBase := registry.Group("/api")
	// 创建子分组
	apiGroup := apiBase.Group("/v1")
	apiGroup.Use(AuthMiddleware())

	// 分组路由
	userHandler := handler.User{}
	router.GET(apiGroup, "/user/:id", userHandler.GetUser)
	router.POST(apiGroup, "/user/search", userHandler.SearchUserList)
	router.POST(apiGroup, "/user/info", userHandler.PostUser)

	for _, item := range registry.Routes() {
		fmt.Println(item.Path, item.Method, item.HandlerName, item.ReqType, item.RespType)
	}

	// 生成 OpenAPI 文档
	if err := gindoc.GenerateOpenAPIDoc(registry.Routes(), ".", "docs/swagger.json"); err != nil {
		log.Printf("生成 OpenAPI 文档失败: %v", err)
	} else {
		fmt.Println("OpenAPI 文档已生成: docs/swagger.json")
	}

	r.Run(":8089")
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		fmt.Println(token)
		c.Next()
	}
}
