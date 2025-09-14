package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-webhook/config"
	"go-webhook/database"
	"go-webhook/redis"
	"go-webhook/routes"

	"github.com/sirupsen/logrus"
)

func main() {
	// 加载配置
	if err := config.Load(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 配置日志
	setupLogging()

	// 初始化数据库
	if err := database.Init(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// 自动迁移数据库表结构
	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to auto migrate database: %v", err)
	}

	// 创建数据库索引
	if err := database.CreateIndexes(); err != nil {
		log.Fatalf("Failed to create database indexes: %v", err)
	}

	// 初始化Redis
	if err := redis.Init(); err != nil {
		logrus.Warnf("Failed to initialize Redis: %v", "Redis will not be available")
	} else {
		defer redis.Close()
	}

	// 设置路由
	router := routes.SetupRoutes()

	// 创建HTTP服务器
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", config.GlobalConfig.Server.Host, config.GlobalConfig.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(config.GlobalConfig.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(config.GlobalConfig.Server.WriteTimeout) * time.Second,
	}

	// 启动服务器
	go func() {
		logrus.Infof("Starting server on %s:%d", config.GlobalConfig.Server.Host, config.GlobalConfig.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")

	// 优雅关闭服务器
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logrus.Fatalf("Server forced to shutdown: %v", err)
	}

	logrus.Info("Server exited")
}

// setupLogging 设置日志配置
func setupLogging() {
	// 设置日志级别
	level, err := logrus.ParseLevel(config.GlobalConfig.Log.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logrus.SetLevel(level)

	// 设置日志格式
	if config.GlobalConfig.Log.Format == "json" {
		logrus.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	// 设置日志输出
	if config.GlobalConfig.Log.Output != "stdout" {
		file, err := os.OpenFile(config.GlobalConfig.Log.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			logrus.Warnf("Failed to open log file: %v, using stdout", err)
		} else {
			logrus.SetOutput(file)
		}
	}
}
