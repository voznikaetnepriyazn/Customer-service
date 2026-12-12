package postgresql

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/voznikaetnepriyazn/Customer-service/internal/models/customer"
	"github.com/voznikaetnepriyazn/Customer-service/internal/storage"

	"github.com/google/uuid"
)

type Storage struct {
	db *sql.DB
}

func New(storagePath string) (*Storage, error) {
	const op = "storage.postgresql.New"

	db, err := sql.Open("pgx", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("%s: failed to ping db: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *Storage) AddURL(cust customer.Customer) (uuid.UUID, error) {
	const op = "storage.postgresql.addURL"

	if cust.Id == uuid.Nil {
		cust.Id = uuid.New()
	}

	query := `
		INSERT INTO customer (Id, FullName, Email, PhoneNumber, City, FullAdress, PostalCode) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING Id`

	var insertedID uuid.UUID
	err := s.db.QueryRow(query, cust.Id, cust.FullName, cust.Email, cust.PhoneNumber, cust.City, cust.FullAdress, cust.PostalCode).Scan(&insertedID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return insertedID, nil
}

func (s *Storage) DeleteURL(id uuid.UUID) error {
	const op = "storage.postgresql.deleteURL"

	stmt, err := s.db.Prepare(
		`DELETE FROM customer WHERE id=$1`)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Storage) GetAllURL() ([]customer.Customer, error) {
	const op = "storage.postgresql.getAllURL"

	query := `SELECT "Id", "FullName", "Email", "PhoneNumber", "City", "FullAdress", "PostalCode" 
              FROM customer 
              ORDER BY "FullName" ASC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var customers []customer.Customer
	for rows.Next() {
		var c customer.Customer
		// Scan correctly works with sql.NullInt64
		err := rows.Scan(&c.Id, &c.FullName, &c.Email, &c.PhoneNumber, &c.City, &c.FullAdress, &c.PostalCode)
		if err != nil {
			return nil, fmt.Errorf("%s: scan failed: %w", op, err)
		}
		customers = append(customers, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows error: %w", op, err)
	}

	return customers, nil
}

func (s *Storage) GetByIdURL(id uuid.UUID) (customer.Customer, error) {
	const op = "storage.postgresql.getByIdURL"

	query := `SELECT "Id", "FullName", "Email", "PhoneNumber", "City", "FullAdress", "PostalCode" FROM customer WHERE "Id" = $1`

	var c customer.Customer
	err := s.db.QueryRow(query, id).Scan(&c.Id, &c.FullName, &c.Email, &c.PhoneNumber, &c.City, &c.FullAdress, &c.PostalCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return customer.Customer{}, fmt.Errorf("%s: %w", op, storage.ErrUrlNotFound)
		}
		return customer.Customer{}, fmt.Errorf("%s: %w", op, err)
	}

	return c, nil
}

func (s *Storage) UpdateURL(cust customer.Customer) error {
	const op = "storage.postgresql.updateURL"

	query := `
		UPDATE customer
		SET "FullName" = $1, "PhoneNumber" = $2, "City" = $3, "FullAdress" = $4, "PostalCode" = $5
		WHERE "Id" = $6`

	result, err := s.db.Exec(query, cust.FullName, cust.PhoneNumber, cust.City, cust.FullAdress, cust.PostalCode, cust.Id)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: failed to get rows affected: %w", op, err)
	}

	if rowsAffected == 0 {
		return storage.ErrUrlNotFound
	}

	return nil
}

func (s *Storage) IsCustomerCreatedURL(id uuid.UUID) (bool, error) {
	const op = "storage.postgresql.IsCustomerCreatedURL"

	_, err := s.GetByIdURL(id)
	if err != nil {
		if errors.Is(err, storage.ErrUrlNotFound) {
			return false, nil
		}
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return true, nil
}
