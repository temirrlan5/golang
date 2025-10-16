package main

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type User struct {
	ID      int     `db:"id"`
	Name    string  `db:"name"`
	Email   string  `db:"email"`
	Balance float64 `db:"balance"`
}

func main() {
	connStr := "host=localhost port=5432 user=postgres password=postgres dbname=postgres sslmode=disable"
	db, err := sqlx.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("ping: %v", err)
	}

	u1 := User{Name: "Alice", Email: "alice@example.com", Balance: 100.00}
	u2 := User{Name: "Bob", Email: "bob@example.com", Balance: 50.00}

	if err := InsertUser(db, u1); err != nil {
		log.Printf("InsertUser u1: %v", err)
	}
	if err := InsertUser(db, u2); err != nil {
		log.Printf("InsertUser u2: %v", err)
	}

	users, _ := GetAllUsers(db)
	fmt.Println("Before transfer:", users)

	if err := TransferBalance(db, 1, 2, 30.0); err != nil {
		log.Printf("Transfer failed: %v", err)
	} else {
		fmt.Println("Transfer succeeded")
	}

	users, _ = GetAllUsers(db)
	fmt.Println("After transfer:", users)
}

func InsertUser(db *sqlx.DB, user User) error {
	query := `INSERT INTO users (name, email, balance) VALUES (:name, :email, :balance)`
	_, err := db.NamedExec(query, user)
	return err
}

func GetAllUsers(db *sqlx.DB) ([]User, error) {
	var users []User
	err := db.Select(&users, "SELECT id, name, email, balance FROM users ORDER BY id")
	return users, err
}

func GetUserByID(db *sqlx.DB, id int) (User, error) {
	var u User
	err := db.Get(&u, "SELECT id, name, email, balance FROM users WHERE id=$1", id)
	return u, err
}

func TransferBalance(db *sqlx.DB, fromID int, toID int, amount float64) error {
	
	tx, err := db.Beginx()
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	var from User
	if err := tx.Get(&from, "SELECT id, balance FROM users WHERE id=$1 FOR UPDATE", fromID); err != nil {
		return fmt.Errorf("fetch sender: %w", err)
	}

	if from.Balance < amount {
		return fmt.Errorf("insufficient funds: have %.2f, need %.2f", from.Balance, amount)
	}

	var to User
	if err := tx.Get(&to, "SELECT id, balance FROM users WHERE id=$1 FOR UPDATE", toID); err != nil {
		return fmt.Errorf("fetch receiver: %w", err)
	}

	_, err = tx.Exec("UPDATE users SET balance = balance - $1 WHERE id = $2", amount, fromID)
	if err != nil {
		return fmt.Errorf("decrease sender: %w", err)
	}

	_, err = tx.Exec("UPDATE users SET balance = balance + $1 WHERE id = $2", amount, toID)
	if err != nil {
		return fmt.Errorf("increase receiver: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}
