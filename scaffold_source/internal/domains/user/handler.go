package user

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/PROJECT_NAME/internal/domains/interfaces"
	"github.com/PROJECT_NAME/internal/domains/model"
	"github.com/PROJECT_NAME/internal/errors"
)

type Handler struct {
	svc        interfaces.UserService
	errHandler *errors.Handler
}

func NewHandler(svc interfaces.UserService, errHandler *errors.Handler) *Handler {
	return &Handler{svc: svc, errHandler: errHandler}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/users", h.getUsers)
	r.Post("/users", h.createUser)
	r.Get("/users/{id}", h.getUser)
	r.Put("/users/{id}", h.updateUser)
	r.Delete("/users/{id}", h.deleteUser)
}

// @Summary		Get all users
// @Description	Get a list of all users
// @Tags			users
// @Accept			json
// @Produce		json
// @Success		200	{array}		model.User
// @Failure		500	{object}	errors.ErrorResponse
// @Router			/users [get]
func (h *Handler) getUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.GetUsers(r.Context())
	if err != nil {
		h.errHandler.Handle(w, r, errors.New(errors.ErrInternal, err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// @Summary		Create a new user
// @Description	Create a new user with the provided data
// @Tags			users
// @Accept			json
// @Produce		json
// @Param			user	body	model.CreateUserDTO	true	"User data"
// @Success		201		"Created"
// @Failure		400		{object}	errors.ErrorResponse
// @Failure		500		{object}	errors.ErrorResponse
// @Router			/users [post]
func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	dto := &model.CreateUserDTO{}
	if err := json.NewDecoder(r.Body).Decode(dto); err != nil {
		h.errHandler.Handle(w, r, errors.New(errors.ErrInternal, err.Error()))
		return
	}

	if err := dto.Validate(); err != nil {
		h.errHandler.Handle(w, r, errors.New(errors.ErrBadRequest, err.Error()))
		return
	}

	if err := h.svc.CreateUser(r.Context(), dto); err != nil {
		h.errHandler.Handle(w, r, errors.New(errors.ErrInternal, err.Error()))
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// @Summary		Get a user by ID
// @Description	Get a user's details by their ID
// @Tags			users
// @Accept			json
// @Produce		json
// @Param			id	path		string	true	"User ID"
// @Success		200	{object}	model.User
// @Failure		400	{object}	errors.ErrorResponse
// @Failure		404	{object}	errors.ErrorResponse
// @Failure		500	{object}	errors.ErrorResponse
// @Router			/users/{id} [get]
func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.errHandler.Handle(w, r, errors.New(errors.ErrBadRequest, "missing user id"))
		return
	}

	var user *model.User
	if err := h.svc.GetUserByID(r.Context(), id, user); err != nil {
		h.errHandler.Handle(w, r, errors.New(errors.ErrInternal, err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// @Summary		Update a user
// @Description	Update a user's details by their ID
// @Tags			users
// @Accept			json
// @Produce		json
// @Param			id		path	string			true	"User ID"
// @Param			user	body	model.UpdateUserDTO	true	"User data"
// @Success		204		"No Content"
// @Failure		400		{object}	errors.ErrorResponse
// @Failure		404		{object}	errors.ErrorResponse
// @Failure		500		{object}	errors.ErrorResponse
// @Router			/users/{id} [put]
func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	// parser body

	// validate

	// ...

	w.WriteHeader(http.StatusNoContent)
}

// @Summary		Delete a user
// @Description	Delete a user by their ID
// @Tags			users
// @Accept			json
// @Produce		json
// @Param			id	path	string	true	"User ID"
// @Success		204	"No Content"
// @Failure		400	{object}	errors.ErrorResponse
// @Failure		404	{object}	errors.ErrorResponse
// @Failure		500	{object}	errors.ErrorResponse
// @Router			/users/{id} [delete]
func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	// delete user

	w.WriteHeader(http.StatusNoContent)
}
