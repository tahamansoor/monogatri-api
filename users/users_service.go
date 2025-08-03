package users

import (
	"monogatari/common"
	"monogatari/database"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserService struct {
	signUp gin.HandlerFunc
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		signUp: func(ctx *gin.Context) {
			var user database.User
			validationErr := ctx.ShouldBindJSON(&user)
			if validationErr != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Error()})
				return
			}

			hashedPassword, err := common.HashString(user.Password)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			user.Password = hashedPassword
			creationError := db.Create(&user).Error
			if creationError != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": creationError.Error()})
				return
			}
			ctx.JSON(http.StatusCreated, gin.H{"id": user.ID})
		},
	}
}
