package user

type Repo interface {
	GetUserByID(id int) (User, error)
	CreateUser(user User) error
}
