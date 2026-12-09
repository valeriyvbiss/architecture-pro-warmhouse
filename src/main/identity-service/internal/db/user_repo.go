package db

import (
	"context"
	"errors"
    "github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")
var ErrEmailExists = errors.New("email already exists")

type User struct {
	ID           int64  `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	FullName     string `json:"full_name"`
}

type House struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	OwnerID int64  `json:"owner_id"`
}

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) CreateUser(ctx context.Context, email, passwordHash, fullName string) (*User, error) {
	var u User
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users."user" (email, password_hash, full_name)
		 VALUES ($1, $2, $3)
		 RETURNING id, email, password_hash, full_name`,
		email, passwordHash, fullName,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName)

	if err != nil {
		// Проверка на уникальность email
		if isUniqueViolation(err) {
			return nil, ErrEmailExists
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := r.pool.QueryRow(ctx,
		`SELECT id, email, password_hash, full_name
		 FROM users."user" WHERE email = $1`, email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) CreateHouse(ctx context.Context, name, address string, ownerID int64) (*House, error) {
	var h House
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users.house (name, address, owner_id)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, address, owner_id`,
		name, address, ownerID,
	).Scan(&h.ID, &h.Name, &h.Address, &h.OwnerID)

	if err != nil {
		return nil, err
	}
	return &h, nil
}

func (r *UserRepo) GetHouse(ctx context.Context, id int64) (*House, error) {
	var h House
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, address, owner_id
		 FROM users.house WHERE id = $1`, id,
	).Scan(&h.ID, &h.Name, &h.Address, &h.OwnerID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &h, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505" // unique_violation
	}
	return false
}
