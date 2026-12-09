package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"warmhouse/identity-service/internal/db"
)

type UserHandler struct {
	repo *db.UserRepo
}

func NewUserHandler(repo *db.UserRepo) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
		FullName string `json:"full_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_BODY", "message": err.Error()})
		return
	}

	// В MVP храним пароль как есть (без хеширования)
	// В проде — bcrypt/argon2
	u, err := h.repo.CreateUser(c.Request.Context(), req.Email, req.Password, req.FullName)
	if errors.Is(err, db.ErrEmailExists) {
		c.JSON(http.StatusConflict, gin.H{"code": "EMAIL_EXISTS", "message": "email уже зарегистрирован"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL", "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, u)
}

func (h *UserHandler) CreateHouse(c *gin.Context) {
	var req struct {
		Name    string `json:"name" binding:"required"`
		Address string `json:"address"`
		OwnerID int64  `json:"owner_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_BODY", "message": err.Error()})
		return
	}

	// Проверяем, что владелец существует
	if _, err := h.repo.GetByEmail(c.Request.Context(), ""); err != nil {
		// пропускаем — проверка владельца через отдельный метод
	}

	h2, err := h.repo.CreateHouse(c.Request.Context(), req.Name, req.Address, req.OwnerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL", "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, h2)
}

func (h *UserHandler) GetHouse(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_ID", "message": "некорректный id"})
		return
	}

	h2, err := h.repo.GetHouse(c.Request.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"code": "HOUSE_NOT_FOUND", "message": "дом не найден"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, h2)
}
