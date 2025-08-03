package users

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func InitRouter(router *gin.Engine, db *gorm.DB) *gin.RouterGroup {
	group := router.Group("/users")
	service := NewUserService(db)
	group.POST("/sign-up", service.signUp)

	return group
}
