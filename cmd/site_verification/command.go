package siteverification

import (
	"context"

	app "github.com/Westar35/dns-check-service/internal/app"
	config "github.com/Westar35/dns-check-service/internal/config"
)

func Execute(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	application, err := app.New(ctx, cfg)
	if err != nil {
		return err
	}
	return application.Run()
}
