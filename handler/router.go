package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "my-product-service/docs"
)

func NewRouter(productHandler *ProductHandler) http.Handler {
	r := chi.NewRouter()

	r.Post("/product", productHandler.CreateProduct)
	r.Patch("/product/{id}", productHandler.PatchProduct)

	r.Get("/api-docs/*", httpSwagger.Handler(httpSwagger.URL("/api-docs/doc.json")))

	r.Get("/healthCheck", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	return r
}
