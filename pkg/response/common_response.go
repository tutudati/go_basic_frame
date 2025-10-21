package response

type PageResponse struct {
	PageNo   uint64 `json:"page_no"`
	Total    uint64 `json:"total"`
	PageSize uint   `json:"page_size"`
	Item     any    `json:"item"`
}
