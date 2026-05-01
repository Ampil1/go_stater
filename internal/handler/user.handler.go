package handler

import (
	"go-starter/internal/model"
	"go-starter/internal/service"
	"go-starter/pkg/utils"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(us *service.UserService) *UserHandler {
	return &UserHandler{userService: us}
}

// GetProfile godoc
// GET /api/v1/users/profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	//	get userID from JWT middleware
	userID := c.GetString("userId")

	user, err := h.userService.GetProfile(
		c.Request.Context(), userID,
	)
	if err != nil {
		utils.NotFound(c, "user not found")
		return
	}

	utils.Success(c, "profile fetched!", user)
}

// UpdateProfile godoc
// PUT /api/v1/users/profile
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetString("userId")

	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	user, err := h.userService.UpdateProfile(
		c.Request.Context(), userID, req,
	)
	if err != nil {
		utils.InternalError(c, "update failed")
		return
	}

	utils.Success(c, "profile updated!", user)
}

// GetAllUsers godoc — admin only
// GET /api/v1/users
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users, err := h.userService.GetAllUsers(c.Request.Context())
	if err != nil {
		utils.InternalError(c, "failed to fetch users")
		return
	}

	utils.Success(c, "users fetched!", gin.H{
		"count": len(users),
		"users": users,
	})
}
