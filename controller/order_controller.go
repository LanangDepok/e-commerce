package controller

import (
	"net/http"

	"github.com/LanangDepok/e-commerce/helper"
	"github.com/LanangDepok/e-commerce/service"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type OrderController struct {
	orderService service.OrderService
}

func NewOrderController(orderService service.OrderService) *OrderController {
	return &OrderController{orderService}
}

func (c *OrderController) Checkout(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uuid.UUID)

	order, err := c.orderService.Checkout(userID)
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	helper.SuccessResponse(w, "payment successful", order)
}

func (c *OrderController) GetOrderHistory(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uuid.UUID)

	orders, err := c.orderService.GetOrderHistory(userID)
	if err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.SuccessResponse(w, "success get order history", orders)
}

func (c *OrderController) GetOrderDetail(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uuid.UUID)
	vars := mux.Vars(r)
	orderID, err := uuid.Parse(vars["id"])
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid order id")
		return
	}

	order, items, err := c.orderService.GetOrderDetail(userID, orderID)
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	result := map[string]interface{}{
		"order": order,
		"items": items,
	}

	helper.SuccessResponse(w, "success get order detail", result)
}
