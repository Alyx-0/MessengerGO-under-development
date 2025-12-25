package main
import (
	"test/core"
)

func main(){
	app := core.Init()
	app.Run("localhost:8080")
}