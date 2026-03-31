package post

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/PROJECT_NAME/internal/domains/interfaces"
	"github.com/PROJECT_NAME/internal/domains/model"
	"github.com/PROJECT_NAME/internal/errors"
	"github.com/google/uuid"
)

type Handler struct {
	svc        interfaces.PostService
	errHandler *errors.Handler
}

func NewHandler(svc interfaces.PostService, errHandler *errors.Handler) *Handler {
	return &Handler{svc: svc, errHandler: errHandler}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		// specific middlewares for post domain
		r.Use(NewSpecificPostMiddleware().Handle)

		r.Post("/posts", h.CreatePost)
		r.Get("/posts/{id}", h.GetPost)
		// ... other routes go here
	})
}

// @Summary		Create a new post
// @Description	Create a new post with the provided data
// @Tags			posts
// @Accept			json
// @Produce		json
// @Param			post	body	model.CreatePostDTO	true	"Post data"
// @Success		201		"Created"
// @Failure		400		{object}	errors.ErrorResponse
// @Failure		500		{object}	errors.ErrorResponse
// @Router			/posts [post]
func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	dto := &model.CreatePostDTO{}

	if err := json.NewDecoder(r.Body).Decode(dto); err != nil {
		h.errHandler.Handle(w, r, errors.New(errors.ErrInternal, err.Error()))
		return
	}

	if err := dto.Validate(); err != nil {
		h.errHandler.Handle(w, r, errors.New(errors.ErrBadRequest, err.Error()))
		return
	}

	if err := h.svc.CreatePost(r.Context(), dto); err != nil {
		h.errHandler.Handle(w, r, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// @Summary		Get a post by ID
// @Description	Get a post's details by its ID
// @Tags			posts
// @Accept			json
// @Produce		json
// @Param			id	path		string	true	"Post ID"
// @Success		200	{object}	model.Post
// @Failure		400	{object}	errors.ErrorResponse
// @Failure		404	{object}	errors.ErrorResponse
// @Failure		500	{object}	errors.ErrorResponse
// @Router			/posts/{id} [get]
func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	post := &model.Post{}
	if err := h.svc.GetPostByID(r.Context(), uuid.MustParse(id), post); err != nil {
		h.errHandler.Handle(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}
