package providers

import (
	"context"
	"time"

	"github.com/PROJECT_NAME/internal/config"
	"github.com/PROJECT_NAME/internal/domains/model"
	"github.com/PROJECT_NAME/internal/errors"
	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/nayla-finance/go-nayla/clients/rest/kyc"
	"github.com/nayla-finance/go-nayla/clients/rest/los"
	"github.com/nayla-finance/go-nayla/logger"
	"github.com/nayla-finance/go-nayla/nats"
	"github.com/nayla-finance/go-nayla/otel"
	"go.uber.org/fx"
)

var Module = fx.Module("providers",
	fx.Provide(NewLogger),
	fx.Provide(NewSignalChannel),
	fx.Provide(NewNatsService),
	fx.Provide(NewOtelClient),
	fx.Provide(NewSentryHandler),
	fx.Provide(NewKYCClient),
	fx.Provide(NewLOSClient),
)

func NewLogger(cfg *config.Config) (logger.Logger, error) {
	return logger.NewLogger(
		logger.WithLogLevel(cfg.App.LogLevel),
		logger.WithSpanLevel(cfg.App.LogLevel),
	)
}

func NewSignalChannel() model.Signal {
	return make(model.Signal, 10)
}

func NewNatsService(cfg *config.Config, log logger.Logger, sig model.Signal, lc fx.Lifecycle) (nats.Service, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	svc, err := nats.NewService(
		ctx,
		nats.WithServers([]string{cfg.Nats.Servers}),
		nats.WithAuthProvider(nats.NewCredsAuth(cfg.Nats.CredsPath)),
		nats.WithClientName(cfg.Nats.ClientName),
		nats.WithLogger(log),
		nats.WithJetstreamEnabled(true),
		nats.WithStream(nats.Stream{
			Name:     cfg.Nats.DefaultStreamName,
			Subjects: cfg.Nats.DefaultStreamSubjects,
		}),
		nats.WithMonitoringInterval(cfg.Nats.Monitoring.Interval),
		nats.WithMonitoringPendingMessagesThreshold(cfg.Nats.Monitoring.PendingMessagesThreshold),
		nats.WithMonitoringExcludedConsumers(cfg.Nats.Monitoring.ExcludedConsumers),
		nats.WithMonitoringOnConsumerRestart(func(ctx context.Context, consumerName string) {
			select {
			case sig <- model.SignalPayload{Type: model.SignalTypeNatsConsumerRestart}:
			default:
				log.Warnw(ctx, "⚠️  Dropping signal – listener not ready")
			}
		}),
	)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			log.Infow(ctx, "🔌 Closing NATS connection")
			return svc.Cleanup(ctx)
		},
	})

	return svc, nil
}

func NewOtelClient(cfg *config.Config, lc fx.Lifecycle) (*otel.Client, error) {
	if !cfg.OpenTelemetry.Enabled {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := otel.NewClient(ctx, otel.WithEnvironment(cfg.App.Env))
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			return client.Shutdown(ctx)
		},
	})

	return client, nil
}

func NewSentryHandler(cfg *config.Config) *sentryhttp.Handler {
	sentry.Init(sentry.ClientOptions{
		Dsn:              cfg.Sentry.Dsn,
		TracesSampleRate: cfg.Sentry.TracesSampleRate,
		Environment:      cfg.App.Env,
	})

	return sentryhttp.New(sentryhttp.Options{
		Repanic:         true,
		WaitForDelivery: true,
	})
}

func NewKYCClient(cfg *config.Config, log logger.Logger) (kyc.Client, error) {
	return kyc.NewClient(
		kyc.WithBaseURL(cfg.KYC.BaseURL),
		kyc.WithAPIKey(cfg.KYC.APIKey),
		kyc.WithLogger(log),
		kyc.WithErrorResponseMapper(func(er kyc.ErrorResponse) error {
			return errors.New(errors.ErrInternal, er.Message)
		}),
	)
}

func NewLOSClient(cfg *config.Config, log logger.Logger) (los.Client, error) {
	return los.NewClient(
		los.WithBaseURL(cfg.LOS.BaseURL),
		los.WithAPIKey(cfg.LOS.APIKey),
		los.WithLogger(log),
		los.WithErrorResponseMapper(func(er los.ErrorResponse) error {
			return errors.New(errors.ErrInternal, er.Message)
		}),
	)
}
