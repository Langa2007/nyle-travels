package dbtool

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func (a App) createAdmin(ctx context.Context, args []string) error {
	email := os.Getenv("ADMIN_EMAIL")
	password := os.Getenv("ADMIN_PASSWORD")
	if len(args) > 0 {
		email = args[0]
	}
	if len(args) > 1 {
		password = args[1]
	}
	first, last := os.Getenv("ADMIN_FIRST_NAME"), os.Getenv("ADMIN_LAST_NAME")
	if email == "" || password == "" || first == "" || last == "" {
		return errors.New("set ADMIN_FIRST_NAME, ADMIN_LAST_NAME, ADMIN_EMAIL, and ADMIN_PASSWORD (or pass email and password)")
	}
	conn, err := connectionURL()
	if err != nil {
		conn, err = adminConnectionURL()
		if err != nil {
			return err
		}
	}
	config, err := pgxpool.ParseConfig(conn)
	if err != nil {
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}
	var exists bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)", email).Scan(&exists); err != nil {
		return err
	}
	if exists {
		a.printf("Admin user with email %s already exists.\n", email)
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `INSERT INTO users(email,password_hash,first_name,last_name,role)
		VALUES($1,$2,$3,$4,'admin')`, email, string(hash), first, last)
	if err != nil {
		return fmt.Errorf("create admin user: %w", err)
	}
	a.printf("Admin user created successfully.\nEmail: %s\nRole: admin\n", email)
	return nil
}

func adminConnectionURL() (string, error) {
	host, user, password, database := os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME")
	if host == "" || user == "" || database == "" {
		return "", errors.New("no database URL set and DB_HOST, DB_USER, and DB_NAME are incomplete")
	}
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}
	if _, err := strconv.Atoi(port); err != nil {
		return "", fmt.Errorf("invalid DB_PORT: %w", err)
	}
	u := &url.URL{
		Scheme: "postgresql",
		User:   url.UserPassword(user, password),
		Host:   host + ":" + port,
		Path:   "/" + database,
	}
	return u.String(), nil
}
