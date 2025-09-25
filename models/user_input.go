package models

type UserInput struct {
	Ans         int    `json:"ans"`
	FromStation string `json:"fromStation"`
	ToStation   string `json:"toStation"`
	Date        string `json:"date"`
}
