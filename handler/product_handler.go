package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"my-product-service/domain"
	"my-product-service/service"
)

type ApiResponse struct {
	Successful bool        `json:"successful"`
	ErrorCode  string      `json:"error_code"`
	Data       interface{} `json:"data,omitempty"`
}

type CreateProductRequest struct {
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	SalePrice   *float64 `json:"sale_price"`
	Price       float64  `json:"price"`
}

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// CreateProduct godoc
// @Summary      Create a product
// @Tags         product
// @Accept       json
// @Produce      json
// @Param        body body CreateProductRequest true "product payload"
// @Success      201 {object} ApiResponse
// @Failure      400 {object} ApiResponse
// @Router       /product [post]
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ApiResponse{Successful: false, ErrorCode: "INVALID_BODY"})
		return
	}

	product := domain.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		SalePrice:   req.SalePrice,
	}

	created, err := h.svc.CreateProduct(r.Context(), product)
	if err != nil {
		writeJSON(w, statusForError(err), ApiResponse{Successful: false, ErrorCode: err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, ApiResponse{
		Successful: true,
		Data: map[string]string{
			"data1": created.ID,
			"data2": created.Name,
		},
	})
}

// PatchProduct godoc
// @Summary      Patch a product, only sends fields that need to change
// @Tags         product
// @Accept       json
// @Produce      json
// @Param        id path string true "product id"
// @Param        body body object true "fields to update"
// @Success      200 {object} ApiResponse
// @Failure      400 {object} ApiResponse
// @Failure      404 {object} ApiResponse
// @Router       /product/{id} [patch]
func (h *ProductHandler) PatchProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// อ่าน body เป็น map ตรงๆ เลย เพื่อรู้ว่า client "ส่ง key ไหนมาบ้าง"
	// (แตกต่างจาก struct ที่บอกไม่ได้ว่า key ไม่มี กับ key มีค่า null)
	var fields map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		writeJSON(w, http.StatusBadRequest, ApiResponse{Successful: false, ErrorCode: "INVALID_BODY"})
		return
	}

	if err := h.svc.PatchProduct(r.Context(), id, fields); err != nil {
		writeJSON(w, statusForError(err), ApiResponse{Successful: false, ErrorCode: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, ApiResponse{Successful: true})
}

func statusForError(err error) int {
	switch err {
	case domain.ErrProductNotFound:
		return http.StatusNotFound
	case domain.ErrNameRequired, domain.ErrPriceInvalid, domain.ErrSalePriceInvalid, domain.ErrSalePriceTooHigh:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, body ApiResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
