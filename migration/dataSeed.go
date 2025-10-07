package migration

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func DataSeed(db *gorm.DB) {
	faculties := []models.Faculties{
		{Name: "คณะวิทยาศาสตร์", FacultiesCode: "D"},
		{Name: "คณะวิศวกรรมศาสตร์", FacultiesCode: "A"},
		{Name: "คณะสถาปัตยกรรมศาสตร์", FacultiesCode: "C"},
	}
	db.Create(&faculties)

	departments := []models.Department{
		{Name: "วิทยาการคอมพิวเตอร์", DepartmentCode: "D-14", FacultiesID: &faculties[0].Id},
		{Name: "วิศวะเครื่องกล", DepartmentCode: "A-01", FacultiesID: &faculties[1].Id},
		{Name: "ออกแบบภายใน", DepartmentCode: "C-11", FacultiesID: &faculties[2].Id},
		{Name: "เคมี", DepartmentCode: "D-12", FacultiesID: &faculties[0].Id},
	}
	db.Create(&departments)

	users := []models.User{
		{Name: "admin", PasswordHash: "admin1234", Role: models.Admin, StoreId: nil, Email: "admin@gmail.com", PhoneNumber: "0999999999"},
		{Name: "Rawipon Ponsarutwanit", StudentID: "b6610450366", PasswordHash: "G1", Role: models.Member, Email: "rawipon.po@ku.th", PhoneNumber: "0933244055", Year: 3, DepartmentID: &departments[0].Id, StoreId: nil},
		{Name: "เจ้าของร้าน Drinkyoursong", StudentID: "b6610450367", PasswordHash: "G1", Role: models.Store_Manager, Email: "drinkyoursong@gmail.com", PhoneNumber: "0911111111", Year: 3, DepartmentID: &departments[0].Id, StoreId: nil},
		{Name: "เจ้าของร้าน HaveBooth", StudentID: "b6610555555", PasswordHash: "G1", Role: models.Store_Manager, Email: "havebooth@gmail.com", PhoneNumber: "0922222222", Year: 2, DepartmentID: &departments[1].Id, StoreId: nil},
		{Name: "เจ้าของร้าน PeddingBooth", StudentID: "b6610666666", PasswordHash: "G1", Role: models.Store_Manager, Email: "peddingbooth@gmail.com", PhoneNumber: "0933333333", Year: 1, DepartmentID: &departments[2].Id, StoreId: nil},
		{Name: "เจ้าของร้าน NoBooth", StudentID: "b6610777777", PasswordHash: "G1", Role: models.Store_Manager, Email: "nobooth@gmail.com", PhoneNumber: "0944444444", Year: 1, DepartmentID: &departments[2].Id, StoreId: nil},
		{Name: "เจ้าของร้าน SuspendedStore", StudentID: "b6610888888", PasswordHash: "G1", Role: models.Store_Manager, Email: "suspendedstore@gmail.com", PhoneNumber: "0955555555", Year: 1, DepartmentID: &departments[2].Id, StoreId: nil},
		{Name: "member ร้าน Drinkyoursong", StudentID: "b6610999999", PasswordHash: "member1234", Role: models.Member, Email: "member.drinkyoursong@gmail.com", PhoneNumber: "0966666666", Year: 1, DepartmentID: &departments[0].Id, StoreId: nil},
		{Name: "member ร้าน HaveBooth", StudentID: "b66111111111", PasswordHash: "member1234", Role: models.Member, Email: "member.havebooth@gmail.com", PhoneNumber: "0977777777", Year: 1, DepartmentID: &departments[1].Id, StoreId: nil},
		{Name: "member ร้าน PeddingBooth", StudentID: "b6612222222", PasswordHash: "member1234", Role: models.Member, Email: "member.peddingbooth@gmail.com", PhoneNumber: "0988888888", Year: 1, DepartmentID: &departments[2].Id, StoreId: nil},
		{Name: "member ร้าน NoBooth", StudentID: "b6613333333", PasswordHash: "member1234", Role: models.Member, Email: "member.nobooth@gmail.com", PhoneNumber: "0999999999", Year: 1, DepartmentID: &departments[2].Id, StoreId: nil},
		{Name: "member ร้าน SuspendedStore", StudentID: "b6614444a4444", PasswordHash: "member1234", Role: models.Member, Email: "member.suspendedstore@gmail.com", PhoneNumber: "1000000000", Year: 1, DepartmentID: &departments[2].Id, StoreId: nil},
	}
	for i := range users {
		temp_hash, err := bcrypt.GenerateFromPassword([]byte(users[i].PasswordHash), 14)
		if err != nil {
			panic("Failed to hash password")
		}
		users[i].PasswordHash = string(temp_hash)
	}
	db.Create(&users)

	storeTypes := []models.StoreType{
		{Name: "ร้านนิสิตตั้งแต่ 3 คนขึ้นไป"},
		{Name: "องค์กรกิจกรรมนิสิต(ชมรม)"},
	}
	db.Create(&storeTypes)

	productTypes := []models.ProductType{
		{Name: "อาหาร"},
		{Name: "เครื่องดื่ม"},
		{Name: "เสื้อผ้า/เครื่องประดับ"},
		{Name: "บริการ"},
		{Name: "อื่นๆ"},
	}
	db.Create(&productTypes)

	stores := []models.Store{
		{Name: "DrinkYourSong", Description: "อิตาเลียนโซดา", Location: "โซน M", ProductTypeId: &productTypes[1].Id, StoreTypeId: &storeTypes[0].Id},
		{Name: "HaveBooth", Description: "เทสตัวมีบูส", Location: "โซน M-12", ProductTypeId: &productTypes[0].Id, StoreTypeId: &storeTypes[1].Id},
		{Name: "PeddingBooth", Description: "เทสตัวรอยืนยัน", Location: "โซน M", ProductTypeId: &productTypes[0].Id, StoreTypeId: &storeTypes[1].Id},
		{Name: "NoBooth", Description: "เทสตัวไม่มีบูส", Location: "โซน M", ProductTypeId: &productTypes[0].Id, StoreTypeId: &storeTypes[1].Id},
		{Name: "SuspendedStore", Description: "เทสตัวถูกระงับ", Location: "โซน M", ProductTypeId: &productTypes[0].Id, StoreTypeId: &storeTypes[1].Id, IsSuspended: true},
		{Name: "icon1", Description: "เทสตัวมีบูส", Location: "โซน M", ProductTypeId: &productTypes[1].Id, StoreTypeId: &storeTypes[1].Id},
		{Name: "icon2", Description: "เทสตัวมีบูส", Location: "โซน M", ProductTypeId: &productTypes[2].Id, StoreTypeId: &storeTypes[0].Id},
		{Name: "icon3", Description: "เทสตัวมีบูส", Location: "โซน M", ProductTypeId: &productTypes[3].Id, StoreTypeId: &storeTypes[1].Id},
		{Name: "icon4", Description: "เทสตัวมีบูส", Location: "โซน M", ProductTypeId: &productTypes[4].Id, StoreTypeId: &storeTypes[0].Id},
		{Name: "check_api", Description: "เทสapi", Location: "โซน M", ProductTypeId: &productTypes[0].Id, StoreTypeId: &storeTypes[0].Id},
	}
	db.Create(&stores)

	// อัปเดต StoreId ให้ user ที่เป็นเจ้าของหรือสมาชิกแต่ละร้าน
	db.Model(&users[2]).Update("StoreId", stores[0].Id)
	db.Model(&users[3]).Update("StoreId", stores[1].Id)
	db.Model(&users[4]).Update("StoreId", stores[2].Id)
	db.Model(&users[5]).Update("StoreId", stores[3].Id)
	db.Model(&users[6]).Update("StoreId", stores[4].Id)
	db.Model(&users[7]).Update("StoreId", stores[0].Id)
	db.Model(&users[8]).Update("StoreId", stores[0].Id)
	db.Model(&users[9]).Update("StoreId", stores[1].Id)
	db.Model(&users[10]).Update("StoreId", stores[2].Id)
	db.Model(&users[11]).Update("StoreId", stores[3].Id)

	booths := []models.Booth{
		{Name: "M-00", Status: models.Approved, StoreId: &stores[0].Id},
		{Name: "M-01", Status: models.Approved, StoreId: &stores[1].Id},
		{Name: "M-02", Status: models.Pending, StoreId: &stores[2].Id},
		{Name: "M-03", Status: models.Free, StoreId: nil},
		{Name: "M-04", Status: models.Free, StoreId: nil},
		{Name: "M-05", Status: models.Approved, StoreId: &stores[5].Id},
		{Name: "M-06", Status: models.Approved, StoreId: &stores[6].Id},
		{Name: "M-07", Status: models.Approved, StoreId: &stores[7].Id},
		{Name: "M-08", Status: models.Approved, StoreId: &stores[8].Id},
		{Name: "M-09", Status: models.Approved, StoreId: &stores[9].Id},
	}
	db.Create(&booths)

	products := []models.Product{
		{Name: "น้ำแดงโซดา", Price: 25, Description: "น้ำแดงโซดา", StoreId: &stores[0].Id},
		{Name: "น้ำเขียวโซดา", Price: 25, Description: "น้ำเขียวโซดา", StoreId: &stores[0].Id},
		{Name: "น้ำส้มโซดา", Price: 25, Description: "น้ำส้มโซดา", StoreId: &stores[0].Id},
		{Name: "น้ำมะนาวโซดา", Price: 30, Description: "น้ำมะนาวโซดา", StoreId: &stores[0].Id},
		{Name: "น้ำแดงมะนาวโซดา", Price: 30, Description: "น้ำแดงมะนาวโซดา", StoreId: &stores[0].Id},
		{Name: "น้ำเขียวมะนาวโซดา", Price: 30, Description: "น้ำเขียวมะนาวโซดา", StoreId: &stores[0].Id},
		{Name: "น้ำส้มมะนาวโซดา", Price: 30, Description: "น้ำส้มมะนาวโซดา", StoreId: &stores[0].Id},
	}
	db.Create(&products)

	keys := []models.Key{
		{Value: "key1", IsUsed: true, IsUseByStoreID: &stores[0].Id},
		{Value: "key2", IsUsed: true, IsUseByStoreID: &stores[1].Id},
		{Value: "key3", IsUsed: true, IsUseByStoreID: &stores[2].Id},
		{Value: "key4", IsUsed: true, IsUseByStoreID: &stores[3].Id},
		{Value: "key5", IsUsed: true, IsUseByStoreID: &stores[4].Id},
		{Value: "key6", IsUsed: false, IsUseByStoreID: nil},
	}
	db.Create(&keys)

	notifications := []models.Notification{
		{Title: "ยินดีต้อนรับสู่ระบบเกษตรแฟร์", Message: "ระบบจัดการร้านค้า KSF", IsRead: false, UserId: &users[1].Id, Type: models.ReadOnly},
	}
	db.Create(&notifications)
}
