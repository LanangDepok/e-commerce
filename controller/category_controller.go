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

type CategoryController struct {
	categoryService service.CategoryService
}

func NewCategoryController(categoryService service.CategoryService) *CategoryController {
	return &CategoryController{categoryService}
}

func (c *CategoryController) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	category, err := c.categoryService.Create(req)
	if err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.SuccessResponse(w, "success add new category", category)
}

func (c *CategoryController) GetAll(w http.ResponseWriter, r *http.Request) {
	params := helper.GetPaginationParams(r)

	categories, meta, err := c.categoryService.GetAll(params)
	if err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.PaginatedSuccessResponse(w, "success get all categories", categories, meta)
}

func (c *CategoryController) GetByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid category id")
		return
	}

	category, err := c.categoryService.GetByID(id)
	if err != nil {
		helper.ErrorResponse(w, http.StatusNotFound, "category not found")
		return
	}

	helper.SuccessResponse(w, "success get category", category)
}

func (c *CategoryController) Update(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid category id")
		return
	}

	var req dto.CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	category, err := c.categoryService.Update(id, req)
	if err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.SuccessResponse(w, "success update category", category)
}

func (c *CategoryController) Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid category id")
		return
	}

	if err := c.categoryService.Delete(id); err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.SuccessResponse(w, "success delete category", nil)
}
