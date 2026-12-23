package admin

import (
	"03-table_join_query/models"

	"github.com/gin-gonic/gin"
)

type ArticleController struct {
	BaseController
}

func (con ArticleController) Index(c *gin.Context) {
	//获取所有的文章
	// articleList := []models.Article{}
	// models.DB.Find(&articleList)
	// c.JSON(200, gin.H{
	// 	"result": articleList,
	// })

	// 查询文章 获取文章对应的分类
	// artlcleList := []models.Article{}
	// // Preload("ArticleCate")里面的 ArticleCate 为 Article struct 中定义的属性 ArticleCate
	// models.DB.Preload("ArticleCate").Find(&artlcleList)
	// c.JSON(200, gin.H{
	// 	"result": artlcleList,
	// })

	// 获取所有的分类
	articleCateList := []models.ArticleCate{}
	models.DB.Preload("Article").Find(&articleCateList)
	c.JSON(200, gin.H{
		"result": articleCateList,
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
