package di

import (
	"example.com/ap1-t03/application"
	"example.com/ap1-t03/datasource"
	"example.com/ap1-t03/domain"
	"example.com/ap1-t03/web"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		datasource.NewStorage,
		fx.Annotate(
			datasource.NewSessionRepository,
			fx.As(new(application.Repository)),
		),
		fx.Annotate(
			domain.NewMinimaxService,
			fx.As(new(domain.GameService)),
		),
		fx.Annotate(
			application.NewSessionService,
			fx.As(new(web.SessionService)),
		),
		web.NewHandler,
		web.NewRouter,
	),
	fx.Invoke(StartHTTPServer),
)
