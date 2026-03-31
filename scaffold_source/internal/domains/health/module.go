package health

import "go.uber.org/fx"

var Module = fx.Module("health",
	fx.Provide(fx.Annotate(NewService, fx.As(new(Service)))),
	fx.Provide(NewHandler),
)
