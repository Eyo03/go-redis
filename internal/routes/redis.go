package redis

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis"
	redisPkg "pluk.platform.services/redis-wrapper/pkg/redis"
)

type apiHealth struct {
	StatusCode int16  `json:"statusCode"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}

type keyValuePair struct {
	Key              string                 `json:"key"`
	ExpirationInMins int                    `json:"expirationInMins"`
	Value            map[string]interface{} `json:"value"`
}

type successModel struct {
	ReturnCode    int    `json:"returnCode"`
	ReturnMessage string `json:"returnMessage"`
	ReturnVal     string `json:"returnVal"`
}

var defaultKeyExp = 5

func init() {

}

func Register(r *gin.Engine) *gin.Engine {

	r.GET("/health", getAPIHealth)
	r.POST("/getKeyValue", getKeyValue)
	r.POST("/setKeyValue", setKeyValue)
	return r

}

func getAPIHealth(c *gin.Context) {

	apiHealthResp := apiHealth{StatusCode: 200, Status: "OK", Message: "Endpoint is active."}
	c.IndentedJSON(http.StatusOK, apiHealthResp)

}

func getKeyValue(c *gin.Context) {

	var newKeyValuePair keyValuePair
	if err := c.BindJSON(&newKeyValuePair); err != nil {
		log.Println("Error marshalling request body to struct : " + err.Error())
		return
	}
	retVal := &keyValuePair{}
	err := redisPkg.GetKeyValue(newKeyValuePair.Key, retVal)
	if err != nil {
		if err == redis.Nil {
			retVal.Key = newKeyValuePair.Key
			c.IndentedJSON(http.StatusOK, retVal)
			return
		}
		log.Println("Error getting value from Redis : " + err.Error())
		return
	}
	c.IndentedJSON(http.StatusOK, retVal)

}

func setKeyValue(c *gin.Context) {

	var newKeyValuePair keyValuePair
	if err := c.BindJSON(&newKeyValuePair); err != nil {
		log.Println("Error marshalling request body to struct : " + err.Error())
		return
	}

	if newKeyValuePair.ExpirationInMins == 0 {
		if rke := os.Getenv("REDIS_KEY_EXP"); rke != "" {
			tmpExpVal, err := strconv.Atoi(rke)
			if err != nil {
				tmpExpVal = 5
			}
			newKeyValuePair.ExpirationInMins = tmpExpVal
		}
	}

	/*
	   *** For debugging purposes - enable only when debugging json data ***
	   s, _ := json.MarshalIndent(newKeyValuePair, "", "\t")
	   log.Println(string(s))
	*/
	err := redisPkg.SetKeyValue(newKeyValuePair.Key, newKeyValuePair, time.Minute*time.Duration(newKeyValuePair.ExpirationInMins))
	if err != nil {
		log.Println("Error getting value from Redis : " + err.Error())
	}
	apiSetResp := successModel{ReturnCode: 0, ReturnMessage: "Success", ReturnVal: newKeyValuePair.Key}
	c.IndentedJSON(http.StatusOK, apiSetResp)

}
