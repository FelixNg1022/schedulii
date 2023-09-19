// go:build wireinject
//go:build wireinject
// +build wireinject

package main

import (
	"github.com/gin-gonic/gin"
	"github.com/google/wire"

	"schedulii/src/db"
	"schedulii/src/handlers"
	"schedulii/src/routes"
	"schedulii/src/services"

	"schedulii/src/handlers/google"
)

var AppSet = wire.NewSet(
	db.NewDatabaseConnection,
	db.NewRedisConnection,
	gin.Default,

	services.NewSessionService,
	wire.Bind(new(handlers.SessionServicer), new(*services.SessionService)),
	handlers.NewGoogleOauthHandler,

	routes.NewRouter,
	routes.NewOauthRouter,

	google.NewGoogleCalendarHandler,
	google.NewGoogleEventHandler,
	routes.NewGoogleRouter,

	NewScheduliiApp,
)

func InitializeApp() (ScheduliiApp, error) {
	wire.Build(AppSet)
	return ScheduliiApp{}, nil
}
