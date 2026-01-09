package controller

import (
	"strconv"
	"wedo/internal/model"
	"wedo/internal/service"
	"wedo/pkg/utils"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService service.UserService
}

func NewUserController(userService service.UserService) *UserController {
	return &UserController{userService: userService}
}

func (c *UserController) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1/users")
	{
		api.POST("", c.CreateUser)
		api.GET("/:id", c.GetUser)
		api.PUT("/:id", c.UpdateUser)
		api.DELETE("/:id", c.DeleteUser)
		api.GET("", c.ListUsers)
	}
}

func (c *UserController) CreateUser(ctx *gin.Context) {
	var user model.User
	if err := ctx.ShouldBindJSON(&user); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	if err := c.userService.Create(&user); err != nil {
		utils.Error(ctx, 500, err.Error())
		return
	}

	utils.Success(ctx, user)
}

func (c *UserController) GetUser(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "Invalid user ID")
		return
	}

	user, err := c.userService.GetByID(uint(id))
	if err != nil {
		utils.NotFound(ctx, "User not found")
		return
	}

	utils.Success(ctx, user)
}

func (c *UserController) UpdateUser(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "Invalid user ID")
		return
	}

	var user model.User
	if err := ctx.ShouldBindJSON(&user); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	user.ID = uint(id)
	if err := c.userService.Update(&user); err != nil {
		utils.Error(ctx, 500, err.Error())
		return
	}

	utils.Success(ctx, user)
}

func (c *UserController) DeleteUser(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "Invalid user ID")
		return
	}

	if err := c.userService.Delete(uint(id)); err != nil {
		utils.Error(ctx, 500, err.Error())
		return
	}

	utils.Success(ctx, gin.H{"message": "User deleted successfully"})
}

func (c *UserController) ListUsers(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	offset := (page - 1) * limit

	users, err := c.userService.List(offset, limit)
	if err != nil {
		utils.Error(ctx, 500, err.Error())
		return
	}

	utils.Success(ctx, users)
}
