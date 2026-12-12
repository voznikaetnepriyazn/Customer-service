package customer

import (
	"database/sql"

	"github.com/google/uuid"
)

type Customer struct {
	Id          uuid.UUID     `json:"id"`
	FullName    string        `json:"fullName,omitempty"`
	Email       string        `json:"email"`
	City        string        `json:"city,omitempty"`
	FullAdress  string        `json:"fullAdress,omitempty"`
	PostalCode  sql.NullInt64 `json:"postalCode,omitempty"`
	PhoneNumber sql.NullInt64 `json:"phoneNumber,omitempty"`
}

type CustomerJSON struct {
	Id          uuid.UUID `json:"id" validate:"required"`
	FullName    string    `json:"fullName"`
	Email       string    `json:"email" validate:"required,email"`
	City        string    `json:"city"`
	FullAdress  string    `json:"fullAdress"`
	PostalCode  *int64    `json:"postalCode,omitempty"`
	PhoneNumber *int64    `json:"phoneNumber,omitempty"`
}

func (c *CustomerJSON) ToDomain() Customer {
	return Customer{
		Id:         c.Id,
		FullName:   c.FullName,
		Email:      c.Email,
		City:       c.City,
		FullAdress: c.FullAdress,
		PostalCode: sql.NullInt64{
			Int64: func() int64 {
				if c.PostalCode != nil {
					return *c.PostalCode
				}
				return 0
			}(),
			Valid: c.PostalCode != nil,
		},
		PhoneNumber: sql.NullInt64{
			Int64: func() int64 {
				if c.PhoneNumber != nil {
					return *c.PhoneNumber
				}
				return 0
			}(),
			Valid: c.PhoneNumber != nil,
		},
	}
}

func (c *Customer) ToJSON() CustomerJSON {
	return CustomerJSON{
		Id:          c.Id,
		FullName:    c.FullName,
		Email:       c.Email,
		City:        c.City,
		FullAdress:  c.FullAdress,
		PostalCode:  valOrNil(c.PostalCode),
		PhoneNumber: valOrNil(c.PhoneNumber),
	}
}

// This helper correctly processing null values from db
func valOrNil(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	return &n.Int64
}
