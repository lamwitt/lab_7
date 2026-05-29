package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"books-api/internal/dto"
	"books-api/internal/middleware"
	"books-api/internal/models"
	"books-api/internal/service"
)

type ProfileController struct {
	profileSvc *service.ProfileService
	authSvc    *service.AuthService
}

func NewProfileController(profileSvc *service.ProfileService, authSvc *service.AuthService) *ProfileController {
	return &ProfileController{profileSvc: profileSvc, authSvc: authSvc}
}

func (c *ProfileController) RegisterRoutes(r *gin.Engine) {
	profile := r.Group("/profile")
	profile.Use(middleware.AuthRequired(c.authSvc))
	{
		profile.GET("", c.Get)
		profile.POST("", c.Update)
	}
}

// Get godoc
// @Summary      Получить профиль
// @Description  Возвращает профиль текущего авторизованного пользователя.
// @Tags         profile
// @Produce      json
// @Success      200  {object}  dto.ProfileResponseDTO
// @Failure      401  {object}  dto.ErrorResponse
// @Security     CookieAuth
// @Router       /profile [get]
func (c *ProfileController) Get(ctx *gin.Context) {
	userID := middleware.GetUserID(ctx)
	user, err := c.profileSvc.GetProfile(ctx.Request.Context(), userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, toProfileDTO(user))
}

// Update godoc
// @Summary      Обновить профиль
// @Description  Обновляет displayName, bio и/или avatarFileId. При указании avatarFileId файл должен принадлежать текущему пользователю.
// @Tags         profile
// @Accept       json
// @Produce      json
// @Param        body  body      dto.UpdateProfileDTO  true  "Поля профиля"
// @Success      200   {object}  dto.ProfileResponseDTO
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      401   {object}  dto.ErrorResponse
// @Failure      403   {object}  dto.ErrorResponse  "Файл принадлежит другому пользователю"
// @Failure      500   {object}  dto.ErrorResponse
// @Security     CookieAuth
// @Router       /profile [post]
func (c *ProfileController) Update(ctx *gin.Context) {
	var body dto.UpdateProfileDTO
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := middleware.GetUserID(ctx)
	user, err := c.profileSvc.UpdateProfile(ctx.Request.Context(), userID, &body)
	if err != nil {
		if errors.Is(err, service.ErrAvatarOwnership) {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "file does not belong to you"})
			return
		}
		if errors.Is(err, service.ErrFileNotFound) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "avatar file not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, toProfileDTO(user))
}

func toProfileDTO(u *models.User) dto.ProfileResponseDTO {
	return dto.ProfileResponseDTO{
		ID:           u.ID,
		Email:        u.Email,
		DisplayName:  u.DisplayName,
		Bio:          u.Bio,
		AvatarFileID: u.AvatarFileID,
		CreatedAt:    u.CreatedAt,
	}
}
