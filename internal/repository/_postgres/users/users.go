package users

import (
	"errors"
	"fmt"
	"go-assignment/internal/repository/_postgres"
	"go-assignment/pkg/modules"
	"time"
)

type Repository struct {
	db               *_postgres.Dialect
	executionTimeout time.Duration
}

func NewUserRepository(db *_postgres.Dialect) *Repository {
	return &Repository{
		db:               db,
		executionTimeout: time.Second * 5,
	}
}

// GetUsers 获取所有用户
func (r *Repository) GetUsers() ([]modules.User, error) {
	var users []modules.User
	// 关键修改：将 users 改为 public.users
	err := r.db.DB.Select(&users, "SELECT id, name, email, age, created_at FROM public.users")
	return users, err
}

// GetUserByID 根据 ID 获取单个用户
func (r *Repository) GetUserByID(id int) (*modules.User, error) {
	var user modules.User
	query := "SELECT id, name, email, age, created_at FROM public.users WHERE id = $1"
	err := r.db.DB.Get(&user, query, id)
	if err != nil {
		return nil, fmt.Errorf("user %d not found", id)
	}
	return &user, nil
}

// CreateUser 创建用户并返回新生成的 ID (作业要求)
func (r *Repository) CreateUser(user modules.User) (int, error) {
	var id int
	// 关键修改：将 users 改为 public.users
	query := "INSERT INTO public.users (name, email, age) VALUES ($1, $2, $3) RETURNING id"
	err := r.db.DB.QueryRow(query, user.Name, user.Email, user.Age).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// UpdateUser 更新用户信息并检查行数 (作业要求)
func (r *Repository) UpdateUser(user modules.User) error {
	query := "UPDATE public.users SET name=$1, email=$2, age=$3 WHERE id=$4"
	res, err := r.db.DB.Exec(query, user.Name, user.Email, user.Age, user.ID)
	if err != nil {
		return err
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		return errors.New("update failed: user does not exist")
	}
	return nil
}

// DeleteUser 删除用户
func (r *Repository) DeleteUser(id int) error {
	res, err := r.db.DB.Exec("DELETE FROM public.users WHERE id = $1", id)
	if err != nil {
		return err
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		return fmt.Errorf("delete failed: user %d not found", id)
	}
	return nil
}
