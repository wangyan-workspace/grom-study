package admin

import (
	"03-table_join_query/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	BaseController
}

// 查数据
func (con UserController) Index(c *gin.Context) {
	// 查询数据库
	// userList := []models.User{}
	// models.DB.Find(&userList)
	// c.JSON(http.StatusOK, gin.H{
	// 	"result": userList,
	// })

	// 查询age 大于20的用户
	userList := []models.User{}
	// 指定条件查找
	models.DB.Where("age > 20").Find(&userList)
	c.JSON(http.StatusOK, gin.H{
		"result": userList,
	})

}

// 增加数据
func (con UserController) Add(c *gin.Context) {
	user := models.User{
		Username: "itying gorm",
		Age:      25,
		Email:    "432342@qq.com",
		AddTime:  int(models.GetUnix()),
	}

	models.DB.Create(&user) // 通过数据的指针来创建
	fmt.Println(user)
	c.String(http.StatusOK, "增加数据成功")
}

// 更新数据
func (con UserController) Edit(c *gin.Context) {
	// 保存所有字段
	// // 查询id等于2的数据
	// user := models.User{
	// 	Id: 2,
	// }
	// models.DB.Find(&user)

	// // 更新数据
	// user.Username = "哈哈"
	// user.Email = "2345834@qq.com"
	// user.AddTime = int(models.GetUnix())
	// models.DB.Save(&user)
	// c.String(http.StatusOK, "修改用户成功")

	// 更新单个列
	// user := models.User{}
	// models.DB.Model(&user).Where("id = ?", 2).Update("username", "啦啦")
	// c.String(http.StatusOK, "修改用户成功")

	user := models.User{}
	models.DB.Where("id = ?", 2).Find(&user)
	user.Username = "gaga"
	user.Email = "dgasdgak@163.com"
	user.AddTime = int(models.GetUnix())
	models.DB.Save(&user)
	c.String(http.StatusOK, "修改用户成功")
}

// 删除数据
func (con UserController) Delete(c *gin.Context) {
	// user := models.User{
	// 	Id: 3,
	// }
	// models.DB.Delete(&user)
	// c.String(http.StatusOK, "删除用户")

	user := models.User{}
	models.DB.Where("username = ?", "itying gorm").Delete(&user)
	c.String(http.StatusOK, "删除用户")
}
