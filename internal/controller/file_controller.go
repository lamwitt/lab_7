package controller

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"books-api/internal/dto"
	"books-api/internal/middleware"
	"books-api/internal/service"
)

type FileController struct {
	fileSvc *service.FileService
	authSvc *service.AuthService
}

func NewFileController(fileSvc *service.FileService, authSvc *service.AuthService) *FileController {
	return &FileController{fileSvc: fileSvc, authSvc: authSvc}
}

func (c *FileController) RegisterRoutes(r *gin.Engine) {
	files := r.Group("/files")
	files.Use(middleware.AuthRequired(c.authSvc))
	{
		files.POST("", c.Upload)
		files.GET("/:fileId", c.Download)
		files.DELETE("/:fileId", c.Delete)
	}
}

// Upload godoc
// @Summary      Загрузка файла
// @Description  Загружает файл потоком в MinIO. Максимальный размер 10 MB.
// @Tags         files
// @Accept       multipart/form-data
// @Produce      json
// @Param        file  formData  file  true  "Файл для загрузки"
// @Success      201   {object}  dto.FileResponseDTO
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      401   {object}  dto.ErrorResponse
// @Failure      413   {object}  dto.ErrorResponse  "Файл слишком большой"
// @Failure      500   {object}  dto.ErrorResponse
// @Security     CookieAuth
// @Router       /files [post]
func (c *FileController) Upload(ctx *gin.Context) {
	header, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "file field is required"})
		return
	}

	f, err := header.Open()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
		return
	}
	defer f.Close()

	userID := middleware.GetUserID(ctx)
	file, err := c.fileSvc.Upload(ctx.Request.Context(), userID, header, f)
	if err != nil {
		if errors.Is(err, service.ErrFileTooLarge) {
			ctx.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file too large (max 10 MB)"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "upload failed"})
		return
	}

	ctx.JSON(http.StatusCreated, dto.FileResponseDTO{
		ID:           file.ID,
		OriginalName: file.OriginalName,
		Size:         file.Size,
		Mimetype:     file.Mimetype,
		CreatedAt:    file.CreatedAt,
	})
}

// Download godoc
// @Summary      Скачать файл
// @Description  Возвращает содержимое файла потоком с заголовками Content-Type, Content-Disposition, Content-Length.
// @Tags         files
// @Produce      application/octet-stream
// @Param        fileId  path  string  true  "UUID файла"
// @Success      200
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      401  {object}  dto.ErrorResponse
// @Failure      403  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Security     CookieAuth
// @Router       /files/{fileId} [get]
func (c *FileController) Download(ctx *gin.Context) {
	fileID, err := parseFileID(ctx)
	if err != nil {
		return
	}

	userID := middleware.GetUserID(ctx)
	result, err := c.fileSvc.GetStream(ctx.Request.Context(), userID, fileID)
	if err != nil {
		handleFileError(ctx, err)
		return
	}

	// DataFromReader передаёт поток клиенту без буферизации в памяти.
	ctx.DataFromReader(
		http.StatusOK,
		result.Size,
		result.File.Mimetype,
		result.Reader,
		map[string]string{
			"Content-Disposition": fmt.Sprintf(`attachment; filename="%s"`, result.File.OriginalName),
		},
	)
}

// Delete godoc
// @Summary      Удалить файл
// @Description  Помечает файл удалённым (Soft Delete) и удаляет объект из MinIO.
// @Tags         files
// @Param        fileId  path  string  true  "UUID файла"
// @Success      204
// @Failure      400  {object}  dto.ErrorResponse
// @Failure      401  {object}  dto.ErrorResponse
// @Failure      403  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Security     CookieAuth
// @Router       /files/{fileId} [delete]
func (c *FileController) Delete(ctx *gin.Context) {
	fileID, err := parseFileID(ctx)
	if err != nil {
		return
	}

	userID := middleware.GetUserID(ctx)
	if err := c.fileSvc.Delete(ctx.Request.Context(), userID, fileID); err != nil {
		handleFileError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func parseFileID(ctx *gin.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(ctx.Param("fileId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid fileId format"})
		return uuid.Nil, err
	}
	return id, nil
}

func handleFileError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrFileNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
	case errors.Is(err, service.ErrFileForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
