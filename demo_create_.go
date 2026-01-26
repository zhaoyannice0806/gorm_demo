package main

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID       uint       `gorm:"primaryKey;autoIncrement" json:"id"`          // Primary key with auto-increment
	Name     string     `gorm:"size:100;not null" json:"name"`               // User name, max 100 chars, required
	Email    *string    `gorm:"size:255;unique" json:"email"`                // Optional email, max 255 chars, unique
	Age      uint8      `gorm:"not null" json:"age"`                         // User age, required, 0-255
	Birthday *time.Time `json:"birthday,omitempty"`                          // Optional birthday, omitted if null in JSON
	// MemberNumber sql.NullString // Uses sql.NullString to handle nullable strings
	// ActivatedAt  sql.NullTime   // Uses sql.NullTime for nullable time fields
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`            // Auto-managed creation time
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`            // Auto-managed update time
}

type CreditCard struct {
	gorm.Model
	Number string
	UserID uint
}

type User_CreditCard struct {
	gorm.Model
	Name        string
	CreditCards CreditCard `gorm:"foreignKey:UserID"`
}

func TestCreateDemo(db *gorm.DB) {

	db.AutoMigrate(&User{})

	db.AutoMigrate(&CreditCard{})

	db.AutoMigrate(&User_CreditCard{})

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

	// 根据map创建
	// 注意当使用map来创建时，钩子方法不会执行，关联不会被保存且不会回写主键。
	db.Debug().Model(&User{}).Create(map[string]interface{}{
		"Name": "Jinzhu", "Age": 18, "Birthday": now(),
	})

	db.Debug().Model(&User{}).Create([]map[string]interface{}{
		{"Name": "Jinzhu2", "Age": 20, "Birthday": now()},
		{"Name": "Jinzhu3", "Age": 22, "Birthday": now()},
	})

	// 关联创建
	db.Debug().Create(&User_CreditCard{
		Name: "John",
		CreditCards: CreditCard{
			Number: "1234567890",
		},
	})

	// 跳过关联创建
	db.Debug().Omit("CreditCards").Create(&User_CreditCard{
		Name: "John2",
		CreditCards: CreditCard{
			Number: "1234567890",
		},
	})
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
