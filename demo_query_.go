package main

import (
	"fmt"

	"gorm.io/gorm"
)

func TestQueryDemo(db *gorm.DB) {
	var user User

	// 获取第一条记录（主键升序）
	db.Debug().First(&user)
	fmt.Println(user)

	// 获取一条记录，没有指定排序字段
	db.Debug().Take(&user)
	fmt.Println(user)
}
