package service

import (
	"strings"
	"time"
)

func CheckAgeAllowed(category string, dob time.Time) (bool, string) {
	age := int(time.Since(dob).Hours() / 24 / 365)
	switch strings.ToLower(category) {
	case "p":
		return true, "Phim phổ biến, mọi lứa tuổi được xem"
	case "k":
		return true, "Phim K, dưới 13 tuổi cần phụ huynh đồng hành"
	case "t13":
		if age < 13 {
			return false, "Phim cấm dưới 13 tuổi"
		}
		return true, "Cho phép"
	case "t16":
		if age < 16 {
			return false, "Phim cấm dưới 16 tuổi"
		}
		return true, "Cho phép"
	case "t18":
		if age < 18 {
			return false, "Phim cấm dưới 18 tuổi"
		}
		return true, "Cho phép"
	default:
		return false, "Danh mục tuổi không hợp lệ"
	}
}
