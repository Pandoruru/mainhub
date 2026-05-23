package core

import "fmt"

// =========================================================================
// 1. PHÂN HỆ TRANG BỊ LÕI (Dữ liệu mở rộng cho Vũ khí, Giáp, Trang sức)
// =========================================================================
type Equipment struct {
	Rarity      int      `json:"rarity"`        // Phẩm cấp (1: Trắng, 2: Xanh, 3: Tím, 4: Cam)
	Level       int      `json:"level"`         // Cấp độ cường hóa
	BaseATK     float64  `json:"base_atk"`      // Sức tấn công gốc
	BaseHP      float64  `json:"base_hp"`       // Lượng máu gốc (Bổ sung để làm Giáp/Giày)
	Star        int      `json:"star"`          // Số Sao
	HiddenStats []string `json:"hidden_stats"`  // Dòng chỉ số ẩn ngẫu nhiên khi lên Sao
	MaxGemSlots int      `json:"max_gem_slots"` // Số lỗ khảm ngọc tối đa
	Gems        []string `json:"gems"`          // Danh sách ID các viên ngọc đã khảm
	IsAwakened  bool     `json:"is_awakened"`   // Trạng thái đột phá thức tỉnh
	SpecialFx   string   `json:"special_fx"`    // Hiệu ứng đặc biệt khi đột phá
}

// Tính toán ATK thực tế tại thời gian chạy (Mỗi cấp tăng 1%)
func (e *Equipment) GetTotalATK() float64 {
	if e == nil {
		return 0
	}
	return e.BaseATK + (e.BaseATK * float64(e.Level) * 0.01)
}

// Tính toán HP thực tế tại thời gian chạy (Mỗi cấp tăng 1%)
func (e *Equipment) GetTotalHP() float64 {
	if e == nil {
		return 0
	}
	return e.BaseHP + (e.BaseHP * float64(e.Level) * 0.01)
}

// =========================================================================
// 2. PHÂN HỆ VẬT PHẨM TỔNG THỂ (Universal Container)
// Mọi thực thể nằm trong hòm đồ (Kiếm, Bình máu, Đá rèn) đều phải là Item
// =========================================================================
type Item struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	Type    string     `json:"type"`              // Loại lớn: "EQUIPMENT" (Trang bị), "CONSUMABLE" (Tiêu hao), "MATERIAL" (Nguyên liệu)
	SubType string     `json:"sub_type"`          // Loại nhỏ: "WEAPON", "ARMOR", "POTION", "FORGE_STONE", "GEM"
	Count   int        `json:"count"`             // Số lượng (Dùng để cộng dồn nguyên liệu cày cuốc)
	EqData  *Equipment `json:"eq_data,omitempty"` // Bộ nhớ động: Chỉ cấp phát khi Type == "EQUIPMENT", đồ thường sẽ là nil
}

// =========================================================================
// 3. PHÂN HỆ HÀNH TRANG & RƯƠNG ĐỒ TỔNG
// =========================================================================
type CharacterInventory struct {
	// Các ô đang mặc trên người (Bắt buộc phải là Item có Type == "EQUIPMENT")
	DharmaTreasure *Item `json:"dharma_treasure"`
	Weapon         *Item `json:"weapon"`
	Armor          *Item `json:"armor"`
	Jewelry        *Item `json:"jewelry"`
	Shoes          *Item `json:"shoes"`
	Mount          *Item `json:"mount"`

	// Kho chứa đồ chung (Đựng hỗn hợp mọi loại Item)
	Slots [10]*Item `json:"slots"`
}

// AddToSlots: Cất vật phẩm vào rương chung (Đã tối ưu hóa thuật toán cộng dồn)
func (inv *CharacterInventory) AddToSlots(item *Item) bool {
	if item == nil {
		return false
	}

	// TỐI ƯU 1: Nếu là Nguyên liệu hoặc Đồ tiêu hao, tìm ô đã có sẵn trùng ID để cộng dồn số lượng
	if item.Type == "MATERIAL" || item.Type == "CONSUMABLE" {
		for i := 0; i < 10; i++ {
			if inv.Slots[i] != nil && inv.Slots[i].ID == item.ID {
				inv.Slots[i].Count += item.Count
				fmt.Printf("\n🎒 [Hành Trang]: Cộng dồn +%d [%s] vào ô số %d (Tổng: %d).\n", item.Count, item.Name, i+1, inv.Slots[i].Count)
				return true
			}
		}
	}

	// TỐI ƯU 2: Nếu là Trang bị (không thể cộng dồn) hoặc không tìm thấy ô cũ, tìm ô trống đầu tiên để nhét vào
	for i := 0; i < 10; i++ {
		if inv.Slots[i] == nil {
			inv.Slots[i] = item
			if item.Count <= 0 {
				item.Count = 1 // Đảm bảo số lượng tối thiểu là 1
			}
			fmt.Printf("\n🎒 [Hành Trang]: Đã cất [%s] x%d vào ô số %d.\n", item.Name, item.Count, i+1)
			return true
		}
	}

	fmt.Printf("\n🚨 [Hành Trang]: Rương đã đầy (10/10), không thể chứa thêm [%s]!\n", item.Name)
	return false
}

// Hàm phụ trợ định dạng hiển thị tên vật phẩm thông minh
func GetItemName(item *Item) string {
	if item == nil {
		return "[Trống]"
	}
	// Nếu là trang bị, hiển thị kèm cấp độ rèn đồ hiện tại
	if item.Type == "EQUIPMENT" && item.EqData != nil {
		return fmt.Sprintf("%s (Cấp %d)", item.Name, item.EqData.Level)
	}
	// Nếu số lượng lớn hơn 1 (đồ cày cuốc), hiển thị kèm số lượng stack
	if item.Count > 1 {
		return fmt.Sprintf("%s x%d", item.Name, item.Count)
	}
	return item.Name
}
