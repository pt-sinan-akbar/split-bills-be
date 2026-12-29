package models

import "time"

type BillData struct {
	ID int64 `gorm:"type:int;primary_key;auto_increment" json:"id,omitempty"`
	// belongs to a Bill
	BillId    string     `gorm:"type:varchar(50);not null" json:"bill_id,omitempty"`
	StoreName string     `gorm:"type:varchar(50)" json:"store_name"`
	SubTotal  float64    `gorm:"type:decimal(10,2)" json:"sub_total"`
	Discount  float64    `gorm:"type:decimal(10,2)" json:"discount"`
	Tax       float64    `gorm:"type:decimal(10,2)" json:"tax"`
	Service   float64    `gorm:"type:decimal(10,2)" json:"service"`
	Rounding  float64    `gorm:"type:decimal(10,2);not null;default:0" json:"rounding"`
	Total     float64    `gorm:"type:decimal(10,2)" json:"total"`
	Misc      string     `gorm:"type:varchar(50)" json:"misc"`
	CreatedAt time.Time  `gorm:"type:timestamp" json:"created_at,omitempty"`
	UpdatedAt time.Time  `gorm:"type:timestamp" json:"updated_at,omitempty"`
	DeletedAt *time.Time `gorm:"type:timestamp" json:"-"`

	// how the charges are shown, these never change an amount
	// service is listed before tax
	ServiceFirst bool `gorm:"not null;default:false" json:"service_first"`
	// the second charge counts from the subtotal plus the first charge
	CompoundCharge bool `gorm:"not null;default:false" json:"compound_charge"`

	Bill *Bill `gorm:"foreignKey:BillId " json:"bill,omitempty"`
}
