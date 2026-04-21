package repository

import (
	"crud-app/config"
	"crud-app/models"
	"database/sql"
	"errors"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		db: config.GetDB(),
	}
}

// Create a new user
func (r *UserRepository) Create(user *models.CreateUserRequest) (*models.User, error) {
	query := `
    INSERT INTO users (name, email, age) 
    VALUES ($1, $2, $3) 
    RETURNING id, name, email, age, created_at, updated_at`

	var newUser models.User
	err := r.db.QueryRow(query, user.Name, user.Email, user.Age).Scan(
		&newUser.ID,
		&newUser.Name,
		&newUser.Email,
		&newUser.Age,
		&newUser.CreatedAt,
		&newUser.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &newUser, nil
}

// Get user by ID
func (r *UserRepository) GetByID(id int) (*models.User, error) {
	query := `SELECT id, name, email, age, created_at, updated_at FROM users WHERE id = $1`

	var user models.User
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Age,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("user not found")
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Get all users
func (r *UserRepository) GetAll() ([]models.User, error) {
	query := `SELECT id, name, email, age, created_at, updated_at FROM users ORDER BY id`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Age,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// Update user
func (r *UserRepository) Update(id int, user *models.UpdateUserRequest) (*models.User, error) {
	query := `
    UPDATE users 
    SET name = $1, email = $2, age = $3, updated_at = CURRENT_TIMESTAMP 
    WHERE id = $4 
    RETURNING id, name, email, age, created_at, updated_at`

	var updatedUser models.User
	err := r.db.QueryRow(query, user.Name, user.Email, user.Age, id).Scan(
		&updatedUser.ID,
		&updatedUser.Name,
		&updatedUser.Email,
		&updatedUser.Age,
		&updatedUser.CreatedAt,
		&updatedUser.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("user not found")
	}

	if err != nil {
		return nil, err
	}

	return &updatedUser, nil
}

// Delete user
func (r *UserRepository) Delete(id int) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}
