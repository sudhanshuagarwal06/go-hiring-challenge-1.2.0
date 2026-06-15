package categories

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type Repository interface {
	GetAllCategories() ([]models.Category, error)
	CreateCategory(category models.Category) (models.Category, error)
}

type Category struct {
	ID   uint   `json:"id,omitempty"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	categories, err := h.repo.GetAllCategories()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := make([]Category, len(categories))
	for i, c := range categories {
		response[i] = Category{Code: c.Code, Name: c.Name}
	}
	api.OKResponse(w, response)
}

func (h *Handler) HandlePost(w http.ResponseWriter, r *http.Request) {
	var input Category
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	if input.Code == "" || input.Name == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "code and name are required")
		return
	}

	created, err := h.repo.CreateCategory(models.Category{Code: input.Code, Name: input.Name})
	if err != nil {
		api.ErrorResponse(w, http.StatusConflict, err.Error())
		return
	}

	api.OKResponse(w, Category{ID: created.ID, Code: created.Code, Name: created.Name})
}
