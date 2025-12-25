package core

import (
	"database/sql"
	"test/core/database"

	"github.com/gin-gonic/gin"
)

var db *sql.DB

func Init() *gin.Engine{
	db = database.ConnectDB(DBConfig.DBName)
	app := gin.Default()
	Setup(app)
	SetupRoutes(app)
	return app
}