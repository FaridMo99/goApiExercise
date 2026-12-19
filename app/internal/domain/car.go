package domain

type Car struct {
	Id       string `json:"id"`
	Brand    string `json:"brand"`
	Model    string `json:"model"`
	Year     int    `json:"year"`
	Color    string `json:"color"`
	ImageUrl string `json:"imageUrl"`
}
