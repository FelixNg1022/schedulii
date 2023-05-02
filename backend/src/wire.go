// go:build wireinject
//go:build wireinject
// +build wireinject

package main

import (
	"github.com/gin-gonic/gin"
	"github.com/google/wire"

	"schedulii/src/db"
	"schedulii/src/handlers"
	"schedulii/src/repositories"
	"schedulii/src/routes"
	"schedulii/src/services"

	"schedulii/src/handlers/google"
)

var AppSet = wire.NewSet(
	db.NewDatabaseConnection,
	db.NewRedisConnection,
	gin.Default,

	repositories.NewEventRepository,
	wire.Bind(new(services.EventRepositor), new(*repositories.EventRepository)),
	services.NewEventService,
	wire.Bind(new(handlers.EventServicer), new(*services.EventService)),
	handlers.NewEventHandler,

	repositories.NewGroupRepository,
	wire.Bind(new(services.GroupRepositor), new(*repositories.GroupRepository)),
	services.NewGroupService,
	wire.Bind(new(handlers.GroupServicer), new(*services.GroupService)),
	handlers.NewGroupHandler,

	repositories.NewUserRepository,
	wire.Bind(new(services.UserRepositor), new(*repositories.UserRepository)),
	services.NewUserService,
	wire.Bind(new(handlers.UserServicer), new(*services.UserService)),
	handlers.NewUserHandler,

	repositories.NewSessionRepository,
	wire.Bind(new(services.SessionRepositor), new(*repositories.SessionRepository)),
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
