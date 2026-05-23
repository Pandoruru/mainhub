package core

// 1. Hồ sơ cơ bản của người chơi
type Profile struct {
	UID   string
	Name  string
	Level int
	Exp   int
}

// 2. Ví tiền tài khoản (Tách riêng để dễ xử lý cộng/trừ tiền ngầm)
type Wallet struct {
	Gold int
	Gems int // Kim cương / Vé quay Gacha
}

// 3. Quản lý danh sách nhân vật/tướng sở hữu
type Hero struct {
	ID              string
	Name            string
	BaseHP          int
	BaseATK         int
	Speed           int
	SkillName       string
	SkillMultiplier float64
}

type Roster struct {
	Heroes []*Hero
}

// 4. Kho chứa trang bị (Sử dụng lại hệ thống kho 10 ô của ông)
type Bag struct {
	Equipment CharacterInventory
}

// ==========================================
// TRÌNH QUẢN LÝ TRẠNG THÁI TOÀN CẦU (GLOBAL STATE)
// ==========================================
type PlayerData struct {
	Profile Profile
	Wallet  Wallet
	Roster  Roster
	Bag     Bag
}

// Hàm khởi tạo tài khoản ban đầu khi người chơi mới vào game
func NewPlayerData(name string, uid string) *PlayerData {
	return &PlayerData{
		Profile: Profile{
			UID:   uid,
			Name:  name,
			Level: 1,
			Exp:   0,
		},
		Wallet: Wallet{
			Gold: 500, // Tặng ít vốn ban đầu để đi Shop
			Gems: 10,  // Tặng ít vé để test tính năng Gacha sau này
		},
		Roster: Roster{
			Heroes: make([]*Hero, 0),
		},
		Bag: Bag{
			Equipment: CharacterInventory{},
		},
	}
}

// --- CÁC HÀM TIỆN ÍCH XỬ LÝ NHANH ---

// Cộng vàng khi nhận quà hoặc đi map về
func (w *Wallet) AddGold(amount int) {
	w.Gold += amount
}

// Trừ vàng khi mua đồ ở Shop ở Main Hub
func (w *Wallet) DeductGold(amount int) bool {
	if w.Gold >= amount {
		w.Gold -= amount
		return true
	}
	return false // Không đủ tiền
}

// Nhận tướng mới khi quay Gacha
func (r *Roster) AddHero(h *Hero) {
	r.Heroes = append(r.Heroes, h)
}
