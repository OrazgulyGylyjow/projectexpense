package repository

import (
	"context"

	"projectexpensive4/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ExpenseRepository struct {
	Ctx    *context.Context
	dbPool *pgxpool.Pool
}

func NewExpenseRepository(ctx *context.Context, dbPool *pgxpool.Pool) *ExpenseRepository {
	return &ExpenseRepository{Ctx: ctx, dbPool: dbPool}
}

func (r *ExpenseRepository) CreateUser(user models.CreateUserReq) error {
	q := `
	insert into users (name,surname,email,phone,address) values ($1,$2,$3,$4,$5)
	`

	_, err := r.dbPool.Exec(*r.Ctx, q, user.Name, user.Surname, user.Email, user.Phone, user.Address)

	return err
}

func (r *ExpenseRepository) LoginUser(userName string) (models.User, error) {
	q := `
	Select name,surname,email,phone,address,id
	from users
	where name=$1
	`

	u := models.User{}

	err := r.dbPool.QueryRow(*r.Ctx, q, userName).Scan(&u.Name, &u.Surname, &u.Email, &u.Phone, &u.Address, &u.Id)

	return u, err
}

func (r *ExpenseRepository) GetUsers() ([]models.User, error) {
	q := `
		select 
		name,
		surname,
		email,
		phone,
		address,
		id
		From users
		`

	rows, err := r.dbPool.Query(*r.Ctx, q)

	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []models.User{}

	for rows.Next() {
		var user models.User
		err = rows.Scan(&user.Name, &user.Surname, &user.Email, &user.Phone, &user.Address, &user.Id)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, nil
}

func (r *ExpenseRepository) UpdateUsers(user models.User) error {
	q := `
	Update users Set name= $1, surname = $2 , email = $3, phone = $4, address = $ 5 where id = $6
	`

	_, err := r.dbPool.Exec(*r.Ctx, q, user.Name, user.Surname, user.Email, user.Phone, user.Address, user.Id)

	return err
}

func (r *ExpenseRepository) DeleteUsers(id int) error {
	q := `
	Delete from users where = $1
	`
	_, err := r.dbPool.Exec(*r.Ctx, q, id)
	return err
}

func (r *ExpenseRepository) GetCategories() ([]models.Category, error) {
	q := `
	select 
	name,
	id
	From categories
	`
	rows, err := r.dbPool.Query(*r.Ctx, q)

	if err != nil {
		return nil, err
	}
	defer rows.Close()
	categories := []models.Category{}

	for rows.Next() {
		var Category models.Category
		err = rows.Scan(&Category.Name, &Category.Id)

		if err != nil {
			return nil, err
		}

		categories = append(categories, Category)
	}

	return categories, nil
}

func (r *ExpenseRepository) GetCategoriesById(id int) (*models.Category, error) {
	q := `
	Select 
	name,
	id
	from categories
	where id = $1
	`

	u := models.Category{}

	err := r.dbPool.QueryRow(*r.Ctx, q, id).Scan(&u.Name, &u.Id)

	return &u, err
}

func (r *ExpenseRepository) CreateCategories(category models.CreateCategoriesReq) error {
	q := `
	insert into categories (name) values ($1)
	`

	_, err := r.dbPool.Exec(*r.Ctx, q, category.Name)

	return err
}

func (r *ExpenseRepository) UpdateCategories(category models.Category) error {
	q := `
	Update categories Set name = $1 where id = $2
	`

	_, err := r.dbPool.Exec(*r.Ctx, q, category.Name, category.Id)

	return err
}

func (r *ExpenseRepository) DeleteCategories(id int) error {
	q := `
	Delete from Categories where id = $1
	`

	_, err := r.dbPool.Exec(*r.Ctx, q, id)

	return err
}

func (r *ExpenseRepository) GetReports(CategoryName string) ([]models.Expense, error) {
	q := `
	 SELECT e.id, c.name AS category, e.amount AS amount
	 FROM expenses e
	 LEFT JOIN categories c ON e.category_id = c.id
	 ORDER BY e.id
	`

	rows, err := r.dbPool.Query(*r.Ctx, q)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	expenses := []models.Expense{}

	for rows.Next() {
		var expense models.Expense
		err = rows.Scan(&expense.Id, &expense.Category, &expense.Amount)

		if err != nil {
			return nil, err
		}

		expenses = append(expenses, expense)
	}

	return expenses, nil
}
