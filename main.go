package main

import (
	"example.com/rest-api-demo/db"
	"example.com/rest-api-demo/routes"
	"github.com/gin-gonic/gin"
)

func main(){
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)
	
	server.Run(":8080") // localhost:8080

}
