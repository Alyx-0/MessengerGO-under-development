package core

import (
	"github.com/gin-gonic/gin"
	"test/core/database"
)

func RegistrationPageHandler(ctx *gin.Context){
	ctx.HTML(200, "registration.html", gin.H{"isReg" : true})
}
func LoginPageHandler(ctx *gin.Context){
	ctx.HTML(200, "login.html", gin.H{"isLog" : true})
}
func HomePageHandler(ctx *gin.Context){
	ctx.HTML(200, "home.html", gin.H{"isHome" : true})
}
func RegistrationHandler(ctx *gin.Context){
	username := ctx.PostForm("username")
	password := ctx.PostForm("password")
	password_check := ctx.PostForm("password_check")
	if password == password_check{
		database.CreateUser(db, username, password)
	}
}

func AdminHandler(ctx *gin.Context){
	ctx.HTML(200, "admin.html", gin.H{
		"users": database.GetUsers(db),
	})
	database.GetUsers(db)
}

func MainHandler(ctx *gin.Context){
	ctx.HTML(200, "main.html", gin.H{"isMain" : true})
}