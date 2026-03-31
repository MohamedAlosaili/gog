package health

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type (
	// Handler handles health check requests
	Handler struct {
		svc Service
	}

	// HealthResponse represents health check response
	HealthResponse struct {
		Status  string `json:"status" example:"ok"`
		Message string `json:"message,omitempty" example:""`
	}
)

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/ping", h.Ping)
	r.Get("/healthz/alive", h.LivenessCheck)
	r.Get("/healthz/ready", h.ReadinessCheck)
}

// @Summary      Liveness check
// @Description  Check if the application is running
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Failure      500  {object}  HealthResponse
// @Router       /healthz/alive [get]
func (h *Handler) LivenessCheck(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.LivenessCheck(r.Context()); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(HealthResponse{Status: "error", Message: err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(HealthResponse{
		Status:  "ok",
		Message: "live and kicking! 🦁",
	})
}

// @Summary      Readiness check
// @Description  Check if the application is ready
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Failure      500  {object}  HealthResponse
// @Router       /healthz/ready [get]
func (h *Handler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.ReadinessCheck(r.Context()); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(HealthResponse{Status: "error", Message: err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(HealthResponse{
		Status:  "ok",
		Message: "ready like a lion, ready to pounce on any incoming requests! 🦁",
	})
}

// @Summary      Ping
// @Description  Tests connectivity by pinging the application, requires authentication to verify caller identity
// @Tags         health
// @Accept       json
// @Produce      json
// @Security     ApiKey
// @Success      200  {object}  HealthResponse
// @Failure      500  {object}  HealthResponse
// @Router       /ping [get]
func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	// Ping used to ping this service using its API key to make sure the connection is working
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(HealthResponse{Status: "ok"})
}
