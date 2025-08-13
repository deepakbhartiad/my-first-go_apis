package controllers

import (
	"github.com/deepak/go-ecom-api/models"
	"github.com/gin-gonic/gin"
)

var dataList = []models.DataListModel{}

func DataList(c *gin.Context) {
	if len(dataList) == 0 {
		for i := 0; i < 5; i++ {

		}

	}
}
