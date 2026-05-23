package forge

import (
	"fmt"
	"math/rand"
	"tbagame/core"
)

// HandleAction: Cổng tiếp nhận duy nhất từ Sảnh Chính gửi sang
func HandleAction(player *core.PlayerData, subAction string, data string) {
	switch subAction {
	case "GET_INIT_DATA":
		fmt.Println("\n🔥 [SERVER] Khởi tạo dữ liệu Lò Rèn thành công!")
		openForgeMenu(player)

	default:
		fmt.Println("🔥 [XƯỞNG RÈN] Lệnh định tuyến không hợp lệ!")
	}
}

// =========================================================================
// INTERFACE MÔ PHỎNG LÒ RÈN (MOCK TERMINAL UI)
// =========================================================================
// =========================================================================
// INTERFACE MÔ PHỎNG LÒ RÈN (MOCK TERMINAL UI)
// =========================================================================
func openForgeMenu(player *core.PlayerData) {
	var targetItem *core.Item

	// Quét thẳng vào túi đồ thật của người chơi, tìm món Trang bị đầu tiên để đưa lên đe
	for _, item := range player.Bag.Equipment.Slots {
		if item != nil && item.Type == "EQUIPMENT" && item.EqData != nil {
			targetItem = item
			break
		}
	}

	// Nếu túi đồ trống, tặng 1 cây kiếm và NÉM VÀO TÚI ĐỒ (Dùng hàm AddToSlots chuẩn chỉ)
	if targetItem == nil {
		fmt.Println("🎒 [LÒ RÈN] Túi đồ trống! Tự đúc 'Kiếm Tân Thủ' và cất vào kho cho bạn.")
		targetItem = &core.Item{
			ID:      "WEP_001",
			Name:    "Kiếm Tân Thủ",
			Type:    "EQUIPMENT",
			SubType: "WEAPON",
			Count:   1,
			EqData: &core.Equipment{
				Rarity:      3,
				Level:       1,
				BaseATK:     100.0,
				MaxGemSlots: 3,
				Gems:        []string{},
				HiddenStats: []string{},
			},
		}
		// Lệnh này chính thức ghi danh cây kiếm vào mảng Slots[10] của Túi đồ
		player.Bag.Equipment.AddToSlots(targetItem)
	}

	// Vòng lặp tương tác tại Xưởng Rèn
	for {
		eq := targetItem.EqData

		fmt.Println("\n-------------------------------------------------------")
		fmt.Printf("🔨 [XƯỞNG RÈN PHÒNG MÁY] Đang thao tác trên: %s\n", targetItem.Name)
		fmt.Printf("📊 Trạng thái: Cấp %d | %d Sao | 💥 ATK Thực tế: %.1f\n", eq.Level, eq.Star, eq.GetTotalATK())
		fmt.Printf("💎 Ngọc đã khảm: %v (Tối đa: %d lỗ)\n", eq.Gems, eq.MaxGemSlots)
		fmt.Printf("✨ Chỉ số ẩn mở khóa: %v\n", eq.HiddenStats)
		fmt.Printf("🔥 Đột phá thức tỉnh: %t [%s]\n", eq.IsAwakened, eq.SpecialFx)
		fmt.Printf("💰 Tài sản hiện có: %d Vàng | 💎 %d Kim Cương\n", player.Wallet.Gold, player.Wallet.Gems)
		fmt.Println("-------------------------------------------------------")
		fmt.Println(" [1] 🔺 Tăng Cấp (Phí cố định: 500 Vàng -> Tăng 1% ATK)")
		fmt.Println(" [2] ⭐ Tăng Sao (Yêu cầu mỗi 10 cấp nâng 1 Sao -> Random dòng ẩn)")
		fmt.Println(" [3] 🔷 Khảm Ngọc (Thử nghiệm khảm viên 'Ngọc_Công_Vương_Giả')")
		fmt.Println(" [4] 🔱 Đột Phá Giới Hạn (Yêu cầu vật phẩm bổ trợ 'Đá Thần Khí')")
		fmt.Println(" [0] 🔙 Rời lò rèn, quay lại Sảnh Chính")
		fmt.Print("Nhập lệnh thực thi: ")

		var choice int
		_, err := fmt.Scanln(&choice)
		if err != nil {
			var discard string
			fmt.Scanln(&discard)
			continue
		}

		switch choice {
		case 1:
			UpgradeLevel(player, targetItem)
		case 2:
			UpgradeStar(targetItem)
		case 3:
			EmbedGem(targetItem, "Ngọc_Công_Vương_Giả")
		case 4:
			Breakthrough(targetItem, "Đá Thần Khí")
		case 0:
			fmt.Println("👉 Đóng cửa lò rèn. Đang quay về Sảnh Chính...")
			return
		default:
			fmt.Println("⚠️ Lệnh rèn không tồn tại trong giáo án!")
		}
	}
}

// =========================================================================
// BỘ THUẬT TOÁN LOGIC LÕI CỦA LÒ RÈN (Đã chuyển sang dùng *core.Item)
// =========================================================================

// 1. TĂNG CẤP TRANG BỊ
func UpgradeLevel(player *core.PlayerData, item *core.Item) bool {
	// BƯỚC BÓC VỎ BẮT BUỘC
	eq := item.EqData
	if eq == nil {
		fmt.Println("❌ Thất bại: Vật phẩm này không phải trang bị, không thể rèn!")
		return false
	}

	upgradeCost := 500
	if player.Wallet.Gold < upgradeCost {
		fmt.Println("❌ Thất bại: Không đủ vàng! Hãy đi cày thêm.")
		return false
	}

	player.Wallet.Gold -= upgradeCost
	eq.Level++ // Đập trực tiếp vào lõi
	return true
}

// 2. TĂNG SAO TRANG BỊ
func UpgradeStar(item *core.Item) bool {
	eq := item.EqData
	if eq == nil {
		return false
	}

	requiredLevel := (eq.Star + 1) * 10
	if eq.Level < requiredLevel {
		fmt.Printf("❌ Thất bại: Cấp trang bị (%d) chưa đạt mốc yêu cầu (%d) để lên %d Sao!\n",
			eq.Level, requiredLevel, eq.Star+1)
		return false
	}

	eq.Star++
	poolStats := []string{"Tỉ lệ bạo kích +5%", "Hút máu +2%", "Xuyên giáp +10%", "Tốc độ đánh +4%"}
	randomStat := poolStats[rand.Intn(len(poolStats))]
	eq.HiddenStats = append(eq.HiddenStats, randomStat)
	return true
}

// 3. KHẢM NGỌC TRANG BỊ
func EmbedGem(item *core.Item, gemID string) bool {
	eq := item.EqData
	if eq == nil {
		return false
	}

	if len(eq.Gems) >= eq.MaxGemSlots {
		fmt.Println("❌ Thất bại: Trang bị đã đầy lỗ, không thể khảm thêm!")
		return false
	}

	eq.Gems = append(eq.Gems, gemID)
	return true
}

// 4. ĐỘT PHÁ TRANG BỊ
func Breakthrough(item *core.Item, conditionItem string) bool {
	eq := item.EqData
	if eq == nil {
		return false
	}

	if eq.IsAwakened {
		fmt.Println("❌ Thất bại: Thần khí này đã thức tỉnh từ trước rồi!")
		return false
	}

	if conditionItem != "Đá Thần Khí" {
		fmt.Println("❌ Thất bại: Thiếu nguyên liệu 'Đá Thần Khí'!")
		return false
	}

	eq.IsAwakened = true
	eq.SpecialFx = "Hào quang rực lửa: Đốt cháy mục tiêu 50HP/s"
	return true
}
