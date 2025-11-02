package models

import (
	"time"

	"gorm.io/gorm"
)

type Status string

const (
	Free     Status = "free"
	Pending  Status = "pending"
	Approved Status = "approved"
)

type Booth struct {
	Id        string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Name      string         `json:"name"`
	Status    Status         `json:"status" gorm:"default:'free'"`
	StoreId   *string        `gorm:"column:store_id"`
	Store     *Store         `gorm:"foreignKey:StoreId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"store"`

	// State object for State Pattern (not stored in DB)
	state BoothState `gorm:"-"`
}

func (b *Booth) InitState() {
	switch b.Status {
	case Free:
		b.state = &FreeState{}
	case Pending:
		b.state = &PendingState{}
	case Approved:
		b.state = &ApprovedState{}
	default:
		b.state = &FreeState{}
	}
}

// Assign booth to store (Free -> Pending)
func (b *Booth) Assign(storeID string) error {
	return b.state.Assign(b, storeID)
}

// Accept booth assignment (Pending -> Approved)
func (b *Booth) Accept() error {
	return b.state.Accept(b)
}

// Reject booth assignment (Pending/Approved -> Free)
func (b *Booth) Reject() error {
	return b.state.Reject(b)
}
