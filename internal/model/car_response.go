package model

import (
	"time"
)

type Car struct {
	Brand string `json:"brand"`
	Model string `json:"model"`
	Year  int    `json:"year"`
}

func (c Car) Validate() []ErrorDetail {
	var err []ErrorDetail
	if c.Brand == "" {
		err = append(err, ErrorDetail{Code: "INVALID_REQUEST", Message: "brand is required", Field: "brand"})
	}
	if c.Model == "" {
		err = append(err, ErrorDetail{Code: "INVALID_REQUEST", Message: "model is required", Field: "model"})
	}
	if c.Year == 0 {
		err = append(err, ErrorDetail{Code: "INVALID_REQUEST", Message: "year is required", Field: "year"})
	}
	currentYear := time.Now().Year()
	if c.Year < 1886 || c.Year > currentYear {
		err = append(err, ErrorDetail{Code: "INVALID_REQUEST", Message: "year is invalid", Field: "year"})
	}
	return err
}
