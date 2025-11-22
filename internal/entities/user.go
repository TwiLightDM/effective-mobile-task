package entities

type User struct {
	Id       string `json:"id"`
	Login    string `json:"login"`
	Password string `json:"password"`
}

type UserRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type UserResponse struct {
	Id       string `json:"id"`
	Login    string `json:"login"`
	Password string `json:"password"`
}
