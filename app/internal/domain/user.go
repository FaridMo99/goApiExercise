package domain

type User struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	Age      int    `json:"age"`
}
