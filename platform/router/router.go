package router

import (
	"encoding/gob"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"

	"SchedGoogleSheetsReader/platform/authenticator"
	"SchedGoogleSheetsReader/platform/middleware"
	"SchedGoogleSheetsReader/web/app/callback"
	"SchedGoogleSheetsReader/web/app/home"
	"SchedGoogleSheetsReader/web/app/login"
	"SchedGoogleSheetsReader/web/app/logout"
	"SchedGoogleSheetsReader/web/app/ping"
	"SchedGoogleSheetsReader/web/app/samplecards"
	"SchedGoogleSheetsReader/web/app/samplevenues"
	"SchedGoogleSheetsReader/web/app/user"
	"SchedGoogleSheetsReader/web/app/venue_uc"
)

// New registers the routes and returns the router.
func New(auth *authenticator.Authenticator) *gin.Engine {
	router := gin.Default()

	// test
	// To store custom types in our cookies,
	// we must first register them using gob.Register
	gob.Register(map[string]interface{}{})

	store := cookie.NewStore([]byte("secret"))
	router.Use(sessions.Sessions("auth-session", store))

	router.Static("/public", "web/static")
	router.LoadHTMLGlob("web/template/*")

	router.GET("/", home.Handler)
	router.GET("/home", home.Handler)
	router.GET("/login", login.Handler(auth))
	router.GET("/callback", callback.Handler(auth))
	router.GET("/user", middleware.IsAuthenticated, user.Handler)
	router.GET("/logout", logout.Handler)
	router.GET("/ping", ping.Handler)
	router.GET("/cardtest", samplecards.Handler)
	router.GET("/venuetest", samplevenues.Handler)
	router.GET("/venue_uc", venue_uc.Handler)
	router.GET("/venue_uc/free-times", venue_uc.Handler_FreeTimes)
	router.GET("/venue_uc/free-dates", venue_uc.Handler_FreeDates)

	//new routes to be api/v1
	baseRoute := "/api/v1"
	router.GET(baseRoute+"/ping", ping.Handler)

	return router
}
