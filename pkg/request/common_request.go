package request

type PageRequest struct {
	PageNo   uint64 `json:"page_no" form:"page_no" binding:"required,gt=0" description:"当前页码"`
	PageSize uint   `json:"page_size" form:"page_size" binding:"required,lte=20" description:"分页大小,最大不能超过20条。"`
}
