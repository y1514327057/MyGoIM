package searchhandler

import (
	"MyAPPFGO/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func Search(c *gin.Context) {
	q := c.Query("query")
	lH := c.Query("limit")
	lRaw, err := strconv.ParseInt(lH, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, "No Avaliable Formate for limit")
	}
	l := int32(lRaw)
	resp, err := service.CallRemoteSearch(q, l)
	if err != nil {
		c.JSON(http.StatusBadRequest, "Remote Search Service Wrong")
	}
	c.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}
