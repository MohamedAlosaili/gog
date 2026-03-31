package user

import (
	"github.com/PROJECT_NAME/internal/domains/interfaces"
	"go.uber.org/fx"
)

var Module = fx.Module("user",
	fx.Provide(fx.Annotate(NewRepository, fx.As(new(Repository)))),
	fx.Provide(fx.Annotate(NewService, fx.As(new(interfaces.UserService)))),
	fx.Provide(NewHandler),
)
