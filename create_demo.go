package main

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type User struct {
	ID       uint       // Standard field for the primary key
	Name     string     // A regular string field
	Email    *string    // A pointer to a string, allowing for null values
	Age      uint8      // An unsigned 8-bit integer
	Birthday *time.Time // A pointer to time.Time, can be null
	// MemberNumber sql.NullString // Uses sql.NullString to handle nullable strings
	// ActivatedAt  sql.NullTime   // Uses sql.NullTime for nullable time fields
	CreatedAt time.Time // Automatically managed by GORM for creation time
	UpdatedAt time.Time // Automatically managed by GORM for update time
}

func TestCreateDemo() {
	dsn := "root:123456@tcp(localhost:3306)/gorm_demo?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("连接失败")
		panic(err)
	} else {
		fmt.Println("连接成功")
	}

	db.AutoMigrate(&User{})

	user := &User{Name: "张三", Age: 18, Email: nil}
	db.Create(&user)

	fmt.Printf("user  id:%d\n", user.ID)

	now := func() *time.Time {
		t := time.Now()
		return &t
	}

	users := []*User{
		{Name: "Jinzhu", Age: 18, Birthday: now()},
		{Name: "Jackson", Age: 19, Birthday: now()},
	}

	// 创建多个记录
	db.Debug().Create(&users)

	// 创建部分字段
	db.Debug().Select("Name", "Age").Create(&user)

	user2 := &User{Name: "张三", Age: 18, Email: nil}
	// 创建忽略字段
	db.Debug().Omit("Name").Create(&user2)

	fmt.Println("批量插入")
	// 批量插入
	users2 := []User{
		{Name: "Jinzhu", Age: 18, Birthday: now()},
		{Name: "Jackson", Age: 19, Birthday: now()},
		{Name: "Jackson2", Age: 29, Birthday: now()},
		{Name: "Jackson3", Age: 39, Birthday: now()},
		{Name: "Jackson4", Age: 49, Birthday: now()},
	}
	db.Debug().Create(&users2)

	// 指定批量插入大小
	users3 := []*User{
		{Name: "Jinzhu", Age: 18, Birthday: now()},
		{Name: "Jackson", Age: 19, Birthday: now()},
		{Name: "Jackson2", Age: 29, Birthday: now()},
		{Name: "Jackson3", Age: 39, Birthday: now()},
		{Name: "Jackson4", Age: 49, Birthday: now()},
	}
	db.Debug().CreateInBatches(users3, 3)

	// geng

}

// BeforeCreate 是 User 模型的钩子函数，在创建用户记录之前执行验证逻辑
// 该函数会检查用户名是否为 "Jinzhu"，如果是则返回错误阻止创建
// 参数:
//
//	tx *gorm.DB - GORM 数据库事务对象
//
// 返回值:
//
//	err error - 如果用户名无效则返回错误，否则返回 nil

// GORM允许用户通过实现这些接口 BeforeSave, BeforeCreate, AfterSave, AfterCreate来自定义钩子
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	fmt.Println("BeforeCreate")
	if u.Name == "" {
		return errors.New("invalid name")
	}
	return
}

// 如果你想跳过Hooks方法，可以使用SkipHooks会话模式，例子如下

// DB.Session(&gorm.Session{SkipHooks: true}).Create(&user)

// DB.Session(&gorm.Session{SkipHooks: true}).Create(&users)

// DB.Session(&gorm.Session{SkipHooks: true}).CreateInBatches(users, 100)
