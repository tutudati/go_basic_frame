package response

type UserResponse struct {
	Id       int64  `json:"id"`
	Nickname string `json:"nickname"`
	Age      uint   `json:"age"`
	Address  string `json:"address"`
}
