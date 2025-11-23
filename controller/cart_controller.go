package controller

import (
	"encoding/json"
	"net/http"

	"github.com/LanangDepok/e-commerce/helper"
	"github.com/LanangDepok/e-commerce/model/dto"
	"github.com/LanangDepok/e-commerce/service"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type CartController struct {
	cartService service.CartService
}

func NewCartController(cartService service.CartService) *CartController {
	return &CartController{cartService}
}

func (c *CartController) AddToCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uuid.UUID)

	var req dto.AddToCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cart, err := c.cartService.AddToCart(userID, req)
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	helper.SuccessResponse(w, "success add to cart", cart)
}

func (c *CartController) GetCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uuid.UUID)

	carts, err := c.cartService.GetCart(userID)
	if err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.SuccessResponse(w, "success get cart", carts)
}

func (c *CartController) UpdateCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uuid.UUID)
	vars := mux.Vars(r)
	cartID, err := uuid.Parse(vars["id"])
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid cart id")
		return
	}

	var req dto.UpdateCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cart, err := c.cartService.UpdateCart(userID, cartID, req)
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	helper.SuccessResponse(w, "success update cart", cart)
}

func (c *CartController) DeleteCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uuid.UUID)
	vars := mux.Vars(r)
	cartID, err := uuid.Parse(vars["id"])
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid cart id")
		return
	}

	if err := c.cartService.DeleteCart(userID, cartID); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	helper.SuccessResponse(w, "success delete cart item", nil)
}
