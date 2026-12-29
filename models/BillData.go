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

	Bill *Bill `gorm:"foreignKey:BillId " json:"bill,omitempty"`
}
