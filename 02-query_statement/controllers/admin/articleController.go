package admin

import (
	"02-query_statement/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ArticleController struct {
	BaseController
}

func (con ArticleController) Index(c *gin.Context) {
	// []models.Article{} —— 切片，才会接收多行结果
	// models.Article{} —— 单个结构体，只会取第一条记录
	articleList := []models.Article{}

	models.DB.Find(&articleList)

	c.JSON(http.StatusOK, gin.H{
		"result": articleList,
	})
}

func (con ArticleController) Add(c *gin.Context) {
	// http://localhost:8081/admin/article/add
	c.String(200, "文章列表-add----")
}

func (con ArticleController) Edit(c *gin.Context) {
	// http://localhost:8081/admin/article/edit
	c.String(200, "文章列表-Edit----")
}
