package models

type User struct {
	Name     string
	Surname  string
	Email    string
	Password string
	Phone    string
	Address  string
	Id       int
}

type Category struct {
	Name string
	Id   int
}

type Report struct {
	Day     string
	Daily   string
	Monthly string
	Years   string
	Id      int
}

type Expense struct {
	Amount   float64
	Id       int
	Category string
}

type LoginUser struct {
	Name     string
	Password string
}

type LoginResponse struct {
	AccessToken  string
	RefreshToken string
}

type CreateUserReq struct {
	Name     string
	Surname  string
	Email    string
	Password string
	Phone    string
	Address  string
}

type CreateCategoriesReq struct {
	Name string
}
