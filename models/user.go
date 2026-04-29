package models

type User struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Email   string  `json:"email"`
	Phone   *string `json:"phone"`
	DOB     *string `json:"dob"`   // 👈 STRING for input
	Address *string `json:"address"`
}