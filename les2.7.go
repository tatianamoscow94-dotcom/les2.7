package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email    string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"`
}

var db *gorm.DB

func initDB() error {
	var err error
	db, err = gorm.Open(sqlite.Open("users.db"), &gorm.Config{})
	if err != nil {
		return err
	}
	return db.AutoMigrate(&User{})
}

func seedTestData() error {
	users := []User{
		{Email: "tatianna@mail.ru", Password: "tati123"},
		{Email: "ivan@mail.ru", Password: "qwerty"},
		{Email: "kirill@mail.ru", Password: "kir1ll56"},
		{Email: "anatolii@mail.ru", Password: "anatolii123"},
		{Email: "user@mail.ru", Password: "password"},
	}

	for _, u := range users {
		res := db.Create(&u)
		if res.Error != nil {
			return res.Error
		}
		fmt.Println("Добавлен:", u.Email)
	}
	return nil
}

func checkAuth(email, password string) string {
	var user User
	res := db.Where("email = ?", email).First(&user)

	if res.Error == gorm.ErrRecordNotFound {
		return "пользователь не найден"
	}
	if res.Error != nil {
		return "ошибка базы данных"
	}
	if user.Password == password {
		return "пароль верный"
	}
	return "пароль неверный"
}

func main() {
	if err := initDB(); err != nil {
		panic(err)
	}

	var count int64
	db.Model(&User{}).Count(&count)
	if count == 0 {
		fmt.Println("Заполняем БД тестовыми данными...")
		if err := seedTestData(); err != nil {
			panic(err)
		}
		fmt.Println("Добавлено 5 пользователей")
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите email: ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	fmt.Print("Введите пароль: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	result := checkAuth(email, password)
	fmt.Println("Результат:", result)
}
