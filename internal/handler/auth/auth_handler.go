package auth

import (
	authdto "dbobackend/internal/dto/auth"
	"dbobackend/internal/middleware"
	"dbobackend/internal/service/auth"

	"github.com/gin-gonic/gin"
	"github.com/helloirfanaditya/go-response"
)

type AuthHandler struct {
	service auth.AuthService
}

func NewAuthHandler(service auth.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

// Register godoc
// @Summary  Register merchant
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    body  body      authdto.RegisterRequest  true  "Register payload"
// @Success  200   {object}  nil
// @Failure  400   {object}  common.ErrorBody
// @Failure  422   {object}  common.ErrorBody
// @Router   /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var input authdto.RegisterRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	if err := h.service.Register(c.Request.Context(), input); err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, nil)
}

// Login godoc
// @Summary  Login
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    body  body      authdto.LoginRequest  true  "Login payload"
// @Success  200   {object}  authdto.LoginResponse
// @Failure  400   {object}  common.ErrorBody
// @Failure  422   {object}  common.ErrorBody
// @Router   /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var input authdto.LoginRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	result, err := h.service.Login(c.Request.Context(), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}

// Refresh godoc
// @Summary  Refresh token pair
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    body  body      authdto.RefreshRequest  true  "Refresh payload"
// @Success  200   {object}  authdto.LoginResponse
// @Failure  401   {object}  common.ErrorBody
// @Failure  422   {object}  common.ErrorBody
// @Router   /auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var input authdto.RefreshRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	result, err := h.service.Refresh(c.Request.Context(), input)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, result)
}

// Profile godoc
// @Summary  Get current user profile
// @Tags     auth
// @Produce  json
// @Security BearerAuth
// @Success  200  {object}  authdto.ProfileResponse
// @Failure  401  {object}  common.ErrorBody
// @Router   /auth/profile [get]
func (h *AuthHandler) Profile(c *gin.Context) {
	userID, _ := middleware.CurrentUserID(c)
	profile, err := h.service.Profile(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, profile)
}
