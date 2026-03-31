package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/go-chi/chi/v5"
	"github.com/nayla-finance/go-nayla/logger"
	"github.com/nayla-finance/go-nayla/middleware"
	"github.com/nayla-finance/go-nayla/nats"
	"github.com/nayla-finance/go-nayla/otel"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.uber.org/fx"

	_ "github.com/PROJECT_NAME/docs"
	"github.com/PROJECT_NAME/internal/config"
	"github.com/PROJECT_NAME/internal/domains/health"
	"github.com/PROJECT_NAME/internal/domains/model"
	"github.com/PROJECT_NAME/internal/domains/post"
	"github.com/PROJECT_NAME/internal/domains/user"
	"github.com/PROJECT_NAME/internal/errors"
)

var Module = fx.Module("server",
	fx.Provide(NewRouter),
	fx.Invoke(RegisterMiddlewares),
	fx.Invoke(RegisterRoutes),
	fx.Invoke(StartServer),
	fx.Invoke(StartSignalListener),
)

func NewRouter() *chi.Mux {
	return chi.NewRouter()
}

// MiddlewareParams groups all middleware dependencies via fx.In.
type MiddlewareParams struct {
	fx.In

	Router        *chi.Mux
	Config        *config.Config
	Logger        logger.Logger
	SentryHandler *sentryhttp.Handler
	OtelClient    *otel.Client `optional:"true"`
}

func RegisterMiddlewares(p MiddlewareParams) error {
	p.Router.Use(p.SentryHandler.Handle)

	if p.Config.OpenTelemetry.Enabled && p.OtelClient != nil {
		p.Router.Use(func(next http.Handler) http.Handler {
			return otelhttp.NewHandler(next, "PROJECT_NAME", otelhttp.WithFilter(func(req *http.Request) bool {
				for _, route := range p.Config.OpenTelemetry.ExcludedRoutes {
					if req.URL.Path == route {
						return false
					}
				}
				return true
			}))
		})

		p.Router.Get("/metrics", promhttp.Handler().ServeHTTP)
	}

	p.Router.Use(middleware.NewRequestIDMiddlewareHTTP().HandleHTTP)

	loggingMiddleware, err := middleware.NewLoggingMiddlewareHTTP(
		middleware.WithLogger(p.Logger),
	)
	if err != nil {
		return err
	}
	p.Router.Use(loggingMiddleware.HandleHTTP)

	authMiddleware, err := middleware.NewAuthMiddlewareHTTP(
		middleware.WithAuthAPIKey(p.Config.Api.Key),
		middleware.WithAuthFallbackToXAPIKeyHeader(true),
		middleware.WithAuthLogger(p.Logger),
		middleware.WithAuthPublicRoutes(p.Config.Api.PublicRoutes),
		middleware.WithAuthOnUnauthorizedHTTP(func(w http.ResponseWriter, r *http.Request) {
			appErr := errors.New(errors.ErrUnauthorized, "unauthorized missing or invalid API key")
			er := &errors.ErrorResponse{
				ErrorCode: appErr.Code,
				Message:   appErr.Message,
				Path:      r.URL.Path,
				Timestamp: time.Now().Format(time.RFC3339),
			}
			er.StatusCode = er.HttpStatus()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(er.StatusCode)
			json.NewEncoder(w).Encode(er)
		}),
	)
	if err != nil {
		return err
	}
	p.Router.Use(authMiddleware.HandleHTTP)

	notFoundMiddleware, err := middleware.NewNotFoundMiddlewareHTTP(
		middleware.WithNotFoundLogger(p.Logger),
		middleware.WithNotFoundOnNotFoundHTTP(func(w http.ResponseWriter, r *http.Request) {
			appErr := errors.New(errors.ErrResourceNotFound, "route not found")
			er := &errors.ErrorResponse{
				ErrorCode: appErr.Code,
				Message:   appErr.Message,
				Path:      r.URL.Path,
				Timestamp: time.Now().Format(time.RFC3339),
			}
			er.StatusCode = er.HttpStatus()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(er.StatusCode)
			json.NewEncoder(w).Encode(er)
		}),
	)
	if err != nil {
		return err
	}
	p.Router.NotFound(notFoundMiddleware.HandleHTTP(nil).ServeHTTP)

	return nil
}

// RouteParams groups all route handler dependencies via fx.In.
type RouteParams struct {
	fx.In

	Router        *chi.Mux
	HealthHandler *health.Handler
	UserHandler   *user.Handler
	PostHandler   *post.Handler
	Config        *config.Config
}

func RegisterRoutes(p RouteParams) {
	p.Router.Get("/api/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/api/docs/swagger.json"),
	))

	p.Router.Route("/api", func(api chi.Router) {
		p.HealthHandler.RegisterRoutes(api)
		p.UserHandler.RegisterRoutes(api)
		p.PostHandler.RegisterRoutes(api)

		// register other routes here
	})
}

// ServerParams groups HTTP server lifecycle dependencies via fx.In.
type ServerParams struct {
	fx.In

	Lifecycle fx.Lifecycle
	Router    *chi.Mux
	Config    *config.Config
	Logger    logger.Logger
}

func StartServer(p ServerParams) {
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", p.Config.App.Port),
		Handler:      p.Router,
		ReadTimeout:  time.Duration(p.Config.App.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(p.Config.App.WriteTimeout) * time.Second,
	}

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					p.Logger.Errorw(ctx, "Server error", "error", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			p.Logger.Infow(ctx, "🔌 Shutting down HTTP server")
			return srv.Shutdown(ctx)
		},
	})
}

// SignalParams groups signal listener dependencies via fx.In.
type SignalParams struct {
	fx.In

	Lifecycle   fx.Lifecycle
	Logger      logger.Logger
	NatsService nats.Service
	Signal      model.Signal
}

func StartSignalListener(p SignalParams) {
	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				for signal := range p.Signal {
					ctx := context.Background()

					p.Logger.Debugw(ctx, "Received signal", "type", signal.Type)
					switch signal.Type {
					case model.SignalTypeNatsConsumerRestart:
						if !p.NatsService.Ping(ctx) {
							p.Logger.Debugw(ctx, "❌ NATS connection is not healthy, reconnecting")
							if err := p.NatsService.Reconnect(ctx); err != nil {
								p.Logger.Errorw(ctx, "❌ Failed to reconnect to NATS", "error", err)
								continue
							}
							p.Logger.Debugw(ctx, "✅ NATS connection reestablished")
						}

						p.Logger.Debugw(ctx, "✅ NATS consumer restart requested")
						// register consumers here if needed
						p.Logger.Debugw(ctx, "✅ NATS consumer restart successful")
					}
				}
				p.Logger.Debugw(context.Background(), "✅ Signal listener stopped")
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			if p.Signal != nil {
				close(p.Signal)
			}
			return nil
		},
	})
}
