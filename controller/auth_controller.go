package controller

import (
	"encoding/json"
	"net/http"

	"github.com/LanangDepok/e-commerce/helper"
	"github.com/LanangDepok/e-commerce/model/dto"
	"github.com/LanangDepok/e-commerce/service"
)

type AuthController struct {
	authService service.AuthService
}

func NewAuthController(authService service.AuthService) *AuthController {
	return &AuthController{authService}
}

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := c.authService.Register(req)
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	helper.SuccessResponse(w, "registration successful", user)
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	response, err := c.authService.Login(req)
	if err != nil {
		helper.ErrorResponse(w, http.StatusUnauthorized, err.Error())
		return
	}

	helper.SuccessResponse(w, "login successful", response)
}
