package main

import (
	"database/sql"
	"lesson4/domain/entities"
	"lesson4/domain/interfaces"
	"lesson4/infrastructure"

	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	db, err := sql.Open("pgx", "host=localhost user=postgres password=postgres dbname=postgres sslmode=disable")
	if err != nil {
		panic(err)
	}
	pingErr := db.Ping()

	if pingErr != nil {
		panic(pingErr)
	}

	var userRepo interfaces.IUserRepository
	userRepo = infrastructure.NewUserRepository(db)

	user := userRepo.GetUserById(1)

	fmt.Println("User ", user.Id, user.Name, user.Age)

	newUser := entities.User{Name: "Kirill", Age: 25}
	userRepo.CreateUser(&newUser)

	fmt.Println("new user ", newUser.Id, newUser.Name, newUser.Age)
}
