package core
import "github.com/gin-gonic/gin"

func Setup(app *gin.Engine){
	app.Static("/style", "./style")
	app.LoadHTMLGlob("./templates/*")
}

type Config struct{
	DBName string
    Port string
}

var DBConfig = Config{
	DBName: "mydb",
	Port: "8080",
}