package main

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type UserResult struct {
	Name string
	Num  int32
}

type UserCard struct {
	Name   string
	Number string
}

func TestQueryDemo(db *gorm.DB) {
	var user User

	ctx := context.Background()

	// 泛型
	user, err := gorm.G[User](db).First(ctx)
	if err == nil {
		fmt.Println(user)
	}

	// 获取第一条记录（主键升序）
	db.Debug().First(&user)
	fmt.Println(user)

	// 获取一条记录，没有指定排序字段
	db.Debug().Take(&user)
	fmt.Println(user)

	// 获取最后一条记录（主键降序）
	db.Debug().Last(&user)
	fmt.Println(user)

	result := map[string]interface{}{}
	db.Debug().Model(&User{}).Where("id = ?", 1).Find(&result)
	fmt.Println(result)

	// 根据ID查询
	db.Debug().Find(&user, 1)
	fmt.Println(user)

	users := []User{}
	db.Debug().Find(&users, []int{1, 2, 3})
	fmt.Println(users)

	res := db.Find(&users)
	fmt.Println(res.Error)
	fmt.Println(res.RowsAffected)

	users2 := []User{}
	db.Model(&User{}).Find(&users2)
	fmt.Println(len(users2))

	users3 := []User{}
	db.Debug().Where("id > ? and id < ?", 1, 10).Find(&users3)
	fmt.Println(len(users3))

	// 指定结构体查询字段
	users4 := []User{}
	db.Debug().Where(&User{Name: "jinzhu"}).Find(&users4)
	fmt.Println(len(users3))

	users5 := []User{}
	db.Debug().Not(User{Name: "jinzhu"}).Find(&users5)
	fmt.Println(len(users5))

	// in
	users6 := []User{}
	db.Debug().Where("name in ?", []string{"jinzhu", "jinzhu2"}).Find(&users6)
	fmt.Println(len(users6))

	//选择特定字段 排序 分页
	users7 := []User{}
	db.Debug().Select("name", "age").Where("name in ?", []string{"jinzhu", "jinzhu2"}).Order("age desc").Limit(5).Offset(1).Find(&users7)
	fmt.Println(users7)

	// group by having
	userReslt := []UserResult{}
	db.Debug().Model(&User{}).Select("name ,count(*) as num ").Group("name").Where("name like ?", "%z%").Having("count(*) > ?", 1).Find(&userReslt)
	fmt.Println(userReslt)

	// Distinct
	users8 := []string{}
	db.Debug().Model(&User{}).Distinct("name").Where("name is not null").Find(&users8)
	fmt.Println(strings.Join(users8, ","))

	// Joins
	userCard := []UserCard{}
	db.Debug().Model(&UserCreditCard{}).Select("user_credit_cards.name, credit_cards.number").Joins("left join credit_cards on credit_cards.user_id = user_credit_cards.id").Where("user_credit_cards.name = ?", "John").Find(&userCard)
	fmt.Println(userCard)

	// count
	var count int64
	db.Debug().Model(&User{}).Count(&count)
	fmt.Println(count)
}
