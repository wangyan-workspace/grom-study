package models

// foreignkey 指定当前表的外键、references 指定关联表中和外键关联的字段
// foreignKey外键  如果是表名称加上Id的话默认也可以不配置   如果不是我们需要通过foreignKey配置外键
// references表示的是主键    默认就是Id   如果是Id的话可以不配置
type ArticleCate struct {
	Id      int
	Title   string
	State   int
	Article []Article `gorm:"foreignKey:CateId;"`
}

func (ArticleCate) TableName() string {
	return "article_cate"
}
