package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"todolist/config"
	"todolist/internal/database"
	"todolist/internal/handler"
	"todolist/internal/middleware"
	"todolist/internal/repository"
	"todolist/internal/service"
	"todolist/pkg/logUtil"
)

func main() {
	fmt.Println("starting...")
	// 初始化配置文件
	config.Init()
	// 初始化日志
	logUtil.InitLogger()
	// 初始化数据库
	db := database.Init()
	logUtil.Logger.Info("配置文件、日志、数据库初始化完成")

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	toDoRepo := repository.NewToDoRepository(db)
	toDoService := service.NewToDoService(toDoRepo)
	toDoHandler := handler.NewToDoListHandler(toDoService)

	engine := gin.Default()

	// 设置路由
	v1 := engine.Group("/api/v1")
	{
		// 用户注册和登录路由
		v1.POST("/user/register", userHandler.Register)
		v1.POST("/user/login", userHandler.Login)

		// 需要认证的路由组
		authed := v1.Group("/todos")
		authed.Use(middleware.JWTAuthMiddleware())
		{
			// 待办事项路由
			authed.GET("/list", toDoHandler.ListByUser)
			authed.POST("/add", toDoHandler.Create)
			authed.GET("/get/:id", toDoHandler.GetByID)
			authed.PUT("/update/:id", toDoHandler.UpdateByID)
			authed.DELETE("/delete/:id", toDoHandler.Delete)

			// 更新用户信息
			authed.PUT("/user/update", userHandler.UpdateUserInfo)
		}
	}

	// 从配置中获取服务端口
	serverPort := config.Get().Server.Port
	if serverPort == "" {
		serverPort = "8080" // 默认端口
	}

	logUtil.Logger.Info("服务启动于", zap.Any("port", serverPort))
	if err := engine.Run(":" + serverPort); err != nil {
		logUtil.Logger.Error("服务启动失败")
	}
}
