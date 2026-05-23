package mainhub

import (
	"fmt"
	"os"

	"tbagame/core"
	"tbagame/forge" // Đã mở khóa đường dẫn tới Xưởng Rèn
	"tbagame/gameplay1"
	"tbagame/gameplay2"
)

func StartHub(playerData *core.PlayerData) {
	for {
		fmt.Println("\n=======================================================")
		fmt.Println("🏰 [SẢNH CHÍNH] - MÔ PHỎNG FRONTEND GỬI API TỚI SERVER:")
		fmt.Println(" --- 8 HỆ THỐNG MODULE MỚI ---")
		fmt.Println(" [1] 📅 Điểm Danh")
		fmt.Println(" [2] 📊 Dashboard (Hồ sơ & Đội hình)")
		fmt.Println(" [3] 🛒 Cửa Hàng (Vàng & Đá Quý)")
		fmt.Println(" [4] 🎒 Túi Đồ (Trang bị, Pháp bảo, Vật phẩm, Mảnh ghép)")
		fmt.Println(" [5] 🎴 Bể Tướng")
		fmt.Println(" [6] 🔨 Lò Rèn (Nâng cấp, Khảm ngọc...)")
		fmt.Println(" [7] 🐎 Thú Cưỡi")
		fmt.Println(" [8] 🏆 Thành Tựu")
		fmt.Println(" [9] 🌲 Bước vào Map ARPG (Cày Vàng & Đồ)")
		fmt.Println(" [10] ⚔️ Bước vào Đấu trường 4v4")
		fmt.Println(" [11] 🎰 Lò Gacha (Module độc lập)")
		fmt.Println(" [0] Tắt Server")
		fmt.Print("Bấm icon (Nhập số): ")

		var choice int
		_, err := fmt.Scanln(&choice)
		if err != nil {
			var discard string
			fmt.Scanln(&discard)
			continue
		}

		// Mô phỏng việc Frontend ném gói tin API qua cho Router của Backend
		switch choice {
		case 1:
			LobbyRouter(playerData, "ICON_ATTENDANCE", "OPEN_UI", "")
		case 2:
			LobbyRouter(playerData, "ICON_DASHBOARD", "SHOW_PROFILE", "")
		case 3:
			LobbyRouter(playerData, "ICON_SHOP", "OPEN_UI", "")
		case 4:
			// Gọi API mở giao diện Túi Đồ
			LobbyRouter(playerData, "ICON_INVENTORY", "OPEN_UI", "")
		case 5:
			LobbyRouter(playerData, "ICON_HERO", "OPEN_UI", "")
		case 6:
			LobbyRouter(playerData, "ICON_FORGE", "GET_INIT_DATA", "")
		case 7:
			LobbyRouter(playerData, "ICON_MOUNT", "OPEN_UI", "")
		case 8:
			LobbyRouter(playerData, "ICON_ACHIEVEMENT", "OPEN_UI", "")
		case 9:
			gameplay1.StartMap(playerData)
		case 10:
			gameplay2.StartArena(playerData)
		case 0:
			fmt.Println("\n👋 Tắt máy chủ an toàn. Hẹn gặp lại!")
			os.Exit(0)
		default:
			fmt.Println("⚠️ Icon chưa được mở khóa!")
		}
	}
}

// =========================================================================
// BỘ ĐỊNH TUYẾN BACKEND (LOBBY ROUTER)
// =========================================================================
func LobbyRouter(player *core.PlayerData, icon string, subAction string, data string) {
	fmt.Printf("\n[SERVER ROUTER] Đã nhận tín hiệu: Icon = %s | Hành động = %s\n", icon, subAction)

	switch icon {
	case "ICON_DASHBOARD":
		if subAction == "SHOW_PROFILE" {
			showProfile(player)
		}

	case "ICON_FORGE":
		forge.HandleAction(player, subAction, data)

	case "ICON_SHOP":
		fmt.Println("-> 🚧 Đã chuyển hướng dữ liệu đến Xưởng CỬA HÀNG (Đang chờ viết code Xưởng)")

	case "ICON_INVENTORY":
		// Đã mở khóa luồng chuyển dữ liệu UI Túi Đồ
		if subAction == "OPEN_UI" {
			openInventoryMenu(player)
		}

	case "ICON_ATTENDANCE", "ICON_HERO", "ICON_MOUNT", "ICON_ACHIEVEMENT":
		fmt.Printf("-> 🚧 Xưởng %s đang được thi công!\n", icon)

	default:
		fmt.Println("-> Lỗi định tuyến: Không tìm thấy Xưởng gia công!")
	}
}

func showProfile(playerData *core.PlayerData) {
	fmt.Println("📋 --- HỒ SƠ TỔNG TÀI KHOẢN ---")
	fmt.Printf("💰 Ví tiền: %d Vàng | 💎 %d Kim Cương\n", playerData.Wallet.Gold, playerData.Wallet.Gems)

	fmt.Printf("👥 Đội hình (%d Tướng):\n", len(playerData.Roster.Heroes))
	for i, h := range playerData.Roster.Heroes {
		fmt.Printf("   - [%d]: %s (HP: %d, ATK: %d)\n", i+1, h.Name, h.BaseHP, h.BaseATK)
	}

	fmt.Println("📦 Kho đồ hiện tại:")
	isEmpty := true
	for i, item := range playerData.Bag.Equipment.Slots {
		if item != nil {
			// Gọi hàm GetItemName để hiển thị tên + cấp độ / số lượng
			fmt.Printf("   - Ô %d: %s", i+1, core.GetItemName(item))

			// Nếu là trang bị thì in thêm chỉ số
			if item.Type == "EQUIPMENT" && item.EqData != nil {
				fmt.Printf(" (Tăng %.1f ATK, %.1f HP)", item.EqData.GetTotalATK(), item.EqData.GetTotalHP())
			}
			fmt.Println()
			isEmpty = false
		}
	}
	if isEmpty {
		fmt.Println("   (Kho đồ trống rỗng)")
	}
}

// =========================================================================
// MÀN HÌNH TÚI ĐỒ (INVENTORY UI)
// =========================================================================
func openInventoryMenu(player *core.PlayerData) {
	fmt.Println("\n=======================================================")
	fmt.Println("🎒 --- TÚI ĐỒ (HÀNH TRANG) ---")

	isEmpty := true
	for i, item := range player.Bag.Equipment.Slots {
		if item != nil {
			// Lấy tên định dạng thông minh
			fmt.Printf("   [%d] %-20s", i+1, core.GetItemName(item))

			// Nếu là trang bị thì moi thêm chỉ số ra in
			if item.Type == "EQUIPMENT" && item.EqData != nil {
				fmt.Printf(" | 💥 ATK: %.1f | ⭐ Sao: %d", item.EqData.GetTotalATK(), item.EqData.Star)
			}

			fmt.Println()
			isEmpty = false
		}
	}

	if isEmpty {
		fmt.Println("   (Túi đồ trống không có hạt bụi)")
	}
	fmt.Println("=======================================================")
}
