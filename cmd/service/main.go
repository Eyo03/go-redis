package main

import (

    "github.com/gin-gonic/gin"
    redisRoutes "pluk.platform.services/redis-wrapper/internal/routes"
    "os"
  

)

func main() {

    router := gin.Default()
    redisRoutes.Register(router)
    servicePort := "8080"
    if sv := os.Getenv("SERVICE_PORT"); sv != "" { servicePort = sv }
    router.Run("0.0.0.0:" + servicePort)

}
