package twitter

// Cost cho biết một lần đọc feed đã phải làm bao nhiêu việc.
type Cost struct {
	Lists  int `json:"lists"`  // Số danh sách phải mở.
	Tweets int `json:"tweets"` // Số tweet phải đọc.
}

// feedStrategy là một cách tạo feed. Mọi bản phải trả về feed giống hệt nhau,
// chỉ khác chỗ tốn công: lúc đăng hay lúc đọc.
//
// Service gọi các hàm này khi đang giữ khóa, sau khi đã cập nhật account.
type feedStrategy interface {
	// posted trả số danh sách có thêm tweet mới.
	posted(author *account, t *Tweet) int
	deleted(author *account, t *Tweet)
	followed(viewer, other *account)
	unfollowed(viewer, other *account)
	// page trả tối đa limit tweet có ID nhỏ hơn before, mới nhất trước.
	page(viewer *account, before int64, limit int) ([]*Tweet, Cost)
}
