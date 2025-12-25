package core
import (
	"github.com/gin-gonic/gin"
)

func SetupRoutes(app *gin.Engine){
	app.GET("/", HomePageHandler)
	app.GET("/registration", RegistrationPageHandler)
	app.GET("/login", LoginPageHandler)
	app.POST("/registration", RegistrationHandler)
	app.GET("/admin", AdminHandler)
	app.GET("/main", MainHandler)
}