package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"my-product-service/domain"
	"my-product-service/service"
)

type stubRepo struct {
	data map[string]domain.Product
}

func newStubRepo() *stubRepo {
	return &stubRepo{data: make(map[string]domain.Product)}
}

func (s *stubRepo) Create(ctx context.Context, p domain.Product) (domain.Product, error) {
	p.ID = "stub-id-1"
	s.data[p.ID] = p
	return p, nil
}

func (s *stubRepo) GetByID(ctx context.Context, id string) (domain.Product, error) {
	p, ok := s.data[id]
	if !ok {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return p, nil
}

func (s *stubRepo) Update(ctx context.Context, p domain.Product) error {
	s.data[p.ID] = p
	return nil
}

func newTestServer() (*httptest.Server, *stubRepo) {
	repo := newStubRepo()
	svc := service.NewProductService(repo)
	h := NewProductHandler(svc)
	router := NewRouter(h)
	return httptest.NewServer(router), repo
}

func TestCreateProduct_EndToEnd(t *testing.T) {
	srv, _ := newTestServer()
	defer srv.Close()

	body := bytes.NewBufferString(`{"name":"Coffee","price":100}`)
	res, err := http.Post(srv.URL+"/product", "application/json", body)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", res.StatusCode)
	}

	var result ApiResponse
	json.NewDecoder(res.Body).Decode(&result)
	if !result.Successful {
		t.Error("expected successful=true")
	}
}

func TestCreateProduct_MissingName_ReturnsBadRequest(t *testing.T) {
	srv, _ := newTestServer()
	defer srv.Close()

	body := bytes.NewBufferString(`{"price":100}`)
	res, err := http.Post(srv.URL+"/product", "application/json", body)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.StatusCode)
	}

	var result ApiResponse
	json.NewDecoder(res.Body).Decode(&result)
	if result.ErrorCode != "NAME_REQUIRED" {
		t.Errorf("expected NAME_REQUIRED, got %s", result.ErrorCode)
	}
}

func TestPatchProduct_OnlySentFieldChanges_EndToEnd(t *testing.T) {
	srv, repo := newTestServer()
	defer srv.Close()

	repo.data["p1"] = domain.Product{ID: "p1", Name: "Old name", Price: 50}

	body := bytes.NewBufferString(`{"name":"New name"}`)
	req, _ := http.NewRequest(http.MethodPatch, srv.URL+"/product/p1", body)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}

	updated := repo.data["p1"]
	if updated.Name != "New name" {
		t.Errorf("expected name updated, got %s", updated.Name)
	}
	if updated.Price != 50 {
		t.Errorf("expected price unchanged (50), got %v", updated.Price)
	}
}

func TestPatchProduct_NotFound_EndToEnd(t *testing.T) {
	srv, _ := newTestServer()
	defer srv.Close()

	body := bytes.NewBufferString(`{"name":"whatever"}`)
	req, _ := http.NewRequest(http.MethodPatch, srv.URL+"/product/missing-id", body)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", res.StatusCode)
	}
}

func TestSwaggerDocs_Served(t *testing.T) {
	srv, _ := newTestServer()
	defer srv.Close()

	res, err := http.Get(srv.URL + "/api-docs/doc.json")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from /api-docs/doc.json, got %d", res.StatusCode)
	}
}
