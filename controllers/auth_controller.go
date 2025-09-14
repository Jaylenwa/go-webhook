package controllers

import (
	"net/http"
	"time"

	"go-webhook/auth"
	"go-webhook/services"

	"github.com/gin-gonic/gin"
)

// AuthController 认证控制器
type AuthController struct {
	userService *services.UserService
}

// NewAuthController 创建认证控制器实例
func NewAuthController() *AuthController {
	return &AuthController{
		userService: services.NewUserService(),
	}
}

// Login 用户登录
func (c *AuthController) Login(ctx *gin.Context) {
	var request struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	// 这里应该验证用户密码，暂时简化处理
	// 在实际应用中，应该使用bcrypt等加密方式验证密码
	user, err := c.userService.GetUserByEmail(request.Email)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error":   "Invalid credentials",
			"message": "Email or password is incorrect",
		})
		return
	}

	// 生成JWT token
	token, err := auth.GenerateToken(user.ID, user.TenantID, user.Email, "user")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to generate token",
			"message": "Internal server error",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"token": token,
			"user": gin.H{
				"id":         user.ID,
				"tenant_id":  user.TenantID,
				"name":       user.Name,
				"email":      user.Email,
				"role":       "user",
				"created_at": user.CreatedAt,
			},
		},
	})
}

// Register 用户注册
func (c *AuthController) Register(ctx *gin.Context) {
	var request struct {
		TenantID uint   `json:"tenant_id" binding:"required"`
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	// 检查用户是否已存在
	existingUser, _ := c.userService.GetUserByEmail(request.Email)
	if existingUser != nil {
		ctx.JSON(http.StatusConflict, gin.H{
			"error":   "User already exists",
			"message": "A user with this email already exists",
		})
		return
	}

	// 创建用户
	user, err := c.userService.CreateUser(request.TenantID, request.Name, request.Email)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to create user",
			"message": err.Error(),
		})
		return
	}

	// 生成JWT token
	token, err := auth.GenerateToken(user.ID, user.TenantID, user.Email, "user")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to generate token",
			"message": "Internal server error",
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": gin.H{
			"token": token,
			"user": gin.H{
				"id":         user.ID,
				"tenant_id":  user.TenantID,
				"name":       user.Name,
				"email":      user.Email,
				"role":       "user",
				"created_at": user.CreatedAt,
			},
		},
		"message": "User registered successfully",
	})
}

// RefreshToken 刷新JWT token
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var request struct {
		Token string `json:"token" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	// 验证当前token
	claims, err := auth.ValidateToken(request.Token)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error":   "Invalid token",
			"message": "Token is invalid or expired",
		})
		return
	}

	// 生成新的token
	newToken, err := auth.RefreshToken(request.Token)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to refresh token",
			"message": "Internal server error",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"token": newToken,
			"user": gin.H{
				"id":         claims.UserID,
				"tenant_id":  claims.TenantID,
				"email":      claims.Email,
				"role":       claims.Role,
				"expires_at": time.Now().Add(24 * time.Hour).Unix(),
			},
		},
		"message": "Token refreshed successfully",
	})
}
