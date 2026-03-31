package serve

import (
	"fmt"

	"github.com/PROJECT_NAME/internal/config"
	"github.com/PROJECT_NAME/internal/db"
	"github.com/PROJECT_NAME/internal/domains/health"
	"github.com/PROJECT_NAME/internal/domains/post"
	"github.com/PROJECT_NAME/internal/domains/user"
	apperrors "github.com/PROJECT_NAME/internal/errors"
	"github.com/PROJECT_NAME/internal/providers"
	"github.com/PROJECT_NAME/internal/server"
	"github.com/spf13/cobra"
	"go.uber.org/fx"
)

func NewServeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the server",
		RunE:  Run,
	}

	cmd.Flags().StringP("config", "c", "config.yaml", "config file")

	return cmd
}

// @Title						PROJECT_NAME
// @Version					    1.0
// @Description				    API for PROJECT_NAME
// @BasePath					/api
// @SecurityDefinitions.apikey	ApiKey
// @In							header
// @Name						Authorization
// @Description			    	Bearer token for authentication
func Run(cmd *cobra.Command, args []string) error {
	configFile, err := cmd.Flags().GetString("config")
	if err != nil {
		return fmt.Errorf("❌ Failed to get config file: %v", err)
	}

	cfg, err := config.Load(configFile)
	if err != nil {
		return fmt.Errorf("❌ Failed to load configuration: %v", err)
	}

	app := fx.New(
		fx.Supply(cfg),
		providers.Module,
		db.Module,
		apperrors.Module,
		health.Module,
		user.Module,
		post.Module,
		server.Module,
	)

	app.Run()

	return nil
}
