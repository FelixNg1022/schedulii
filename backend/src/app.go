package main

import (
	"encoding/gob"

	"schedulii/src/middleware"
	"schedulii/src/routes"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

type ScheduliiApp struct {
	db           *pgxpool.Pool
	rdb          *redis.Client
	ginEngine    *gin.Engine
	router       routes.Router
	oauthRouter  routes.OauthRouter
	googleRouter routes.GoogleRouter
}

func NewScheduliiApp(
	db *pgxpool.Pool,
	rdb *redis.Client,
	ginEngine *gin.Engine,
	router routes.Router,
	oauthRouter routes.OauthRouter,
	googleRouter routes.GoogleRouter,
) ScheduliiApp {
	app := ScheduliiApp{
		db:           db,
		rdb:          rdb,
		ginEngine:    ginEngine,
		router:       router,
		oauthRouter:  oauthRouter,
		googleRouter: googleRouter,
	}
	app.setup()
	return app
}

func (sa *ScheduliiApp) setup() {
	// needed for the Google Oauth process. Not sure where else to register this.
	gob.Register(oauth2.Token{})
	store := cookie.NewStore([]byte("secret"))
	sa.ginEngine.Use(sessions.Sessions("schedulii", store))
	sa.ginEngine.Use(gin.Logger())
	sa.ginEngine.Use(middleware.CORSMiddleware)

	sa.router.SetupRoutes()
	sa.oauthRouter.SetupOauthRoutes()

	sa.googleRouter.SetupGoogleRoutes()
}

func (sa *ScheduliiApp) Run() error {
	panic(sa.ginEngine.Run(":8080"))
}

func (sa *ScheduliiApp) Teardown() {
	sa.db.Close()
	// close redis?
}
