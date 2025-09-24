package user_repository

import "github.com/jonasaraldi/go-auth/domain/entities"

var users []entities.User

func init() {
	users = append(users, entities.User{Name: "Jonas", Email: "jonasaraldi@gmail.com", Password: "123"})
	users = append(users, entities.User{Name: "Lucas", Email: "lucasmarques@gmail.com", Password: "124"})
}

func Find(email string, password string) *entities.User {
	for _, user := range users {
		if user.Email == email && user.Password == password {
			return &user
		}
	}

	return nil
}
