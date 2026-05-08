package infrastructure

import (
	"database/sql"
	"lesson4/domain/entities"
	"log"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetUserById(id int64) *entities.User {
	log.SetFlags(0)
	res := r.db.QueryRow(`select "Id","Name","Age" from public."Users" where "Id" = $1 limit 1`, id)
	var user entities.User
	if err := res.Scan(&user.Id, &user.Name, &user.Age); err != nil {
		log.Println("Error ", err)
		if err == sql.ErrNoRows {
			log.Println("No user found for id ", id)
			return nil
		}
	}
	return &user
}
func (r *UserRepository) GetAllUsers() []entities.User {
	log.SetFlags(0)
	var users []entities.User
	res, err := r.db.Query(`select "Id","Name","Age" from public."Users"`)
	if err != nil {
		log.Println(err)
		return users
	}
	defer res.Close()
	for res.Next() {
		var user entities.User
		if err := res.Scan(&user.Id, &user.Name, &user.Age); err != nil {
			log.Println("Error ", err)
			return []entities.User{}
		}
		users = append(users, user)
	}
	if err := res.Err(); err != nil {
		log.Println("Error ", err)
		return []entities.User{}
	}
	return users
}
func (r *UserRepository) CreateUser(user *entities.User) {
	err := r.db.QueryRow(`INSERT INTO "Users" ("Name","Age") values($1,$2) returning "Id"`, user.Name, user.Age).Scan(&user.Id)
	if err != nil {
		log.Println("Error ", err)
		return
	}
	log.Println("inserted ", user.Id)
}
func (r *UserRepository) UpdateUser(user *entities.User) {

}
func (r *UserRepository) DeleteUser(id int64) {

}
