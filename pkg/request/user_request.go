package request

type UserPageRequest struct {
	PageRequest
	Nickname string `json:"nickname" description:"用户昵称"`
}
