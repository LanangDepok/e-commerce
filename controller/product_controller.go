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

type ProductController struct {
	productService service.ProductService
}

func NewProductController(productService service.ProductService) *ProductController {
	return &ProductController{productService}
}

func (c *ProductController) Create(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "failed to parse form")
		return
	}

	// Parse JSON data
	var req dto.CreateProductRequest
	if err := json.Unmarshal([]byte(r.FormValue("data")), &req); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid request data")
		return
	}

	// Handle image upload
	var imageURL string
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		imageURL, err = helper.UploadImage(file, header)
		if err != nil {
			helper.ErrorResponse(w, http.StatusInternalServerError, "failed to upload image")
			return
		}
	}

	product, err := c.productService.Create(req, imageURL)
	if err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.SuccessResponse(w, "success add new product", product)
}

func (c *ProductController) GetAll(w http.ResponseWriter, r *http.Request) {
	params := helper.GetPaginationParams(r)

	products, meta, err := c.productService.GetAll(params)
	if err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.PaginatedSuccessResponse(w, "success get all products", products, meta)
}

func (c *ProductController) GetByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid product id")
		return
	}

	product, err := c.productService.GetByID(id)
	if err != nil {
		helper.ErrorResponse(w, http.StatusNotFound, "product not found")
		return
	}

	helper.SuccessResponse(w, "success get product", product)
}

func (c *ProductController) GetByCategoryID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	categoryID, err := uuid.Parse(vars["categoryId"])
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid category id")
		return
	}

	params := helper.GetPaginationParams(r)

	products, meta, err := c.productService.GetByCategoryID(categoryID, params)
	if err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.PaginatedSuccessResponse(w, "success get products by category", products, meta)
}

func (c *ProductController) Update(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid product id")
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "failed to parse form")
		return
	}

	// Parse JSON data
	var req dto.UpdateProductRequest
	if err := json.Unmarshal([]byte(r.FormValue("data")), &req); err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid request data")
		return
	}

	// Handle image upload (optional)
	var imageURL string
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		imageURL, err = helper.UploadImage(file, header)
		if err != nil {
			helper.ErrorResponse(w, http.StatusInternalServerError, "failed to upload image")
			return
		}
	}

	product, err := c.productService.Update(id, req, imageURL)
	if err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.SuccessResponse(w, "success update product", product)
}

func (c *ProductController) Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		helper.ErrorResponse(w, http.StatusBadRequest, "invalid product id")
		return
	}

	if err := c.productService.Delete(id); err != nil {
		helper.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	helper.SuccessResponse(w, "success delete product", nil)
}
