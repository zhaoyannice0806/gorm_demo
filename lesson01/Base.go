package lesson01

import (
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

func Test() {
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

	db.Debug().Create(&users)

}
