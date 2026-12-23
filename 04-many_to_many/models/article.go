package models

// foreignkey 指定当前表的外键、references 指定关联表中和外键关联的字段
type Article struct {
	Id     int
	Title  string
	CateId int // 外键
	State  int
	// ArticleCate ArticleCate `gorm:"foreignKey:CateId;references:Id"`
}

func (Article) TableName() string {
	return "article"
}
