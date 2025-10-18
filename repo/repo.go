package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/Aleksandr-gif1/feedback-bot/modles"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GetUserCity(ctx context.Context, UserID int64) (string, error)
// CreatUser(ctx context.Context, UserID int64) error
// UpdateCity(ctx context.Context, UserID int64, city string) error

type Repo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) Repo {
	return Repo{
		db: db,
	}
}

// работа с бд запросы в неё
func (r *Repo) GetUserCity(ctx context.Context, UserID int64) (string, error) {
	var city string
	row := r.db.QueryRow(ctx, "select coalesce(city,'') from users where id=$1", UserID)
	err := row.Scan(&city)
	if err != nil {
		return "", fmt.Errorf("Error fmt.Scan %w", err)
	}
	return city, nil
}

func (r *Repo) CreatUser(ctx context.Context, UserID int64) error {
	_, err := r.db.Exec(ctx, "INSERT INTO users (id) VALUES ($1)", UserID)
	if err != nil {
		return fmt.Errorf("error db,Exec: %w", err)
	}
	return nil
}

func (r *Repo) UpdateCity(ctx context.Context, UserID int64, city string) error {
	_, err := r.db.Exec(ctx, "update users set city = $1 where id = $2", city, UserID)
	if err != nil {
		return fmt.Errorf("Error db.Exec: %w", err)
	}
	return nil
}

func (r *Repo) GetUser(ctx context.Context, UserId int64) (*modles.User, error) {
	row := r.db.QueryRow(ctx, "select id,coalesce(city, ''),created_at from users where id = $1", UserId)
	user := modles.User{}
	err := row.Scan(&user.ID, &user.City, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("Error db.Exec: %w", err)
	}
	return &user, nil
}
