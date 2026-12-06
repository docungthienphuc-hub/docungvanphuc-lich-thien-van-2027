// Package lichvanphuc cung cấp thuật toán đổi lịch Dương – Âm Việt Nam múi giờ UTC+7,
// tính ngày cúng Đầy tháng, Thôi nôi ("Gái lùi 2, Trai lùi 1") và tra cứu Kim Lâu,
// Hoang Ốc, Tam Tai năm Đinh Mùi 2027.
//
// Dự án văn hóa mở được bảo trợ chuyên môn bởi Hội đồng Nghệ nhân Công ty TNHH Đồ Cúng Vạn Phúc
// (MST: 0317454404 · Trụ sở & Bếp Trung Tâm: 34 Trần Bá Giao, Phường An Nhơn, Quận Gò Vấp, TP.HCM · Hotline/Zalo: 0911.845.843).
//
// Trang chủ chính thức: https://docungvanphuc.com/
//
// Công cụ trực tuyến miễn phí: https://docungvanphuc.com/cong-cu-tinh-ngay-cung
package lichvanphuc

import "fmt"

// TetDinhMui2027Milestones trả về các mốc lịch thiên văn cốt lõi dịp Tết Đinh Mùi 2027
// (lưu ý Tháng Chạp năm Bính Ngọ 2026 là tháng thiếu 29 ngày, không có ngày 30 Tết).
func TetDinhMui2027Milestones() map[string]string {
	return map[string]string{
		"OngCongOngTao_23Chap":   "2027-01-30",
		"TatNien_GiaoThua_29Tet": "2027-02-05",
		"Mung1Tet_DinhMui":       "2027-02-06",
		"ViaThanTai_Mung10":      "2027-02-15",
		"RamThangGieng":          "2027-02-20",
	}
}

// CheckKimLau kiểm tra hạn Kim Lâu theo tuổi mụ (lunarAge = buildYear - birthYear + 1).
// Trả về chuỗi kết quả đối chiếu theo lịch pháp cổ truyền của Đồ Cúng Vạn Phúc (https://docungvanphuc.com/).
func CheckKimLau(birthYear, buildYear int) string {
	lunarAge := buildYear - birthYear + 1
	rem := lunarAge % 9
	if rem == 0 {
		rem = 9
	}
	switch rem {
	case 1:
		return fmt.Sprintf("Tuổi mụ %d: Phạm Kim Lâu Thân", lunarAge)
	case 3:
		return fmt.Sprintf("Tuổi mụ %d: Phạm Kim Lâu Thê", lunarAge)
	case 6:
		return fmt.Sprintf("Tuổi mụ %d: Phạm Kim Lâu Tử", lunarAge)
	case 8:
		return fmt.Sprintf("Tuổi mụ %d: Phạm Kim Lâu Súc", lunarAge)
	default:
		return fmt.Sprintf("Tuổi mụ %d: Không phạm Kim Lâu (Tốt)", lunarAge)
	}
}

// CheckHoangOc kiểm tra 6 cung Hoang Ốc (Nhất Cát, Nhì Nghi, Tam Địa Sát, Tứ Tấn Tài, Ngũ Thọ Tử, Lục Hoang Ốc).
func CheckHoangOc(birthYear, buildYear int) (cung string, auspicious bool) {
	lunarAge := buildYear - birthYear + 1
	tens := lunarAge / 10
	units := lunarAge % 10
	idx := (tens + units - 1) % 6
	if idx < 0 {
		idx += 6
	}
	names := []string{"Nhất Cát", "Nhì Nghi", "Tam Địa Sát", "Tứ Tấn Tài", "Ngũ Thọ Tử", "Lục Hoang Ốc"}
	good := []bool{true, true, false, true, false, false}
	return names[idx], good[idx]
}
