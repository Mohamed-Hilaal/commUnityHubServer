package main

import (
	"fmt"
	"github.com/Mohamed-Hilaal/commUnityHubServer/routes"
)

func main() {
    router := routes.SetupRouter()
    fmt.Println("Server starting on :8080")
    router.Run(":8080")
}