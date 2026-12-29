package manager

import (
	"fmt"
	"github.com/pt-sinan-akbar/models"
	"gorm.io/gorm"
	"time"
)

type BillItemManager struct {
	DB *gorm.DB
}

func NewBillItemManager(DB *gorm.DB) BillItemManager {
	return BillItemManager{DB}
}

func (bim BillItemManager) DynamicUpdateItem(itemId int, name string, price float64, quantity int) (bool, error) {
	item, err := bim.GetByID(itemId)
	if err != nil {
		return false, fmt.Errorf("failed to get item: %v", err)
	}
	if item.Price == price && item.Qty == int64(quantity) {
		if item.Name != name {
			// only name has changed, update it
			item.Name = name
			err = bim.EditAsync(itemId, item)
			if err != nil {
				return false, fmt.Errorf("failed to update item name: %v", err)
			}
			return true, nil
		} else {
			return false, fmt.Errorf("no changes detected")
		}
	}
	item.Name = name
	item.Qty = int64(quantity)
	item.Price = price
	item.Subtotal = price * float64(quantity)

	err = bim.EditAsync(itemId, item)
	if err != nil {
		return false, fmt.Errorf("failed to update item: %v", err)
	}
	return false, nil
}

func (bim BillItemManager) GetByID(id int) (models.BillItem, error) {
	var obj models.BillItem
	result := bim.DB.Where("id = ? AND deleted_at IS NULL", id).Preload("Bill").Preload("BillMember").First(&obj)
	return obj, result.Error
}

func (bim BillItemManager) GetAll() ([]models.BillItem, error) {
	var obj []models.BillItem
	result := bim.DB.Where("deleted_at IS NULL").Preload("Bill").Find(&obj)
	return obj, result.Error
}

func (bim BillItemManager) CreateAsync(billItem models.BillItem) (models.BillItem, error) {
	position, err := nextPosition(bim.DB, &models.BillItem{}, billItem.BillId)
	if err != nil {
		return models.BillItem{}, err
	}
	billItem.Position = position
	result := bim.DB.Create(&billItem)
	return billItem, result.Error
}

func (bim BillItemManager) DeleteAsync(id int) error {
	tx := bim.DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	obj, err := bim.GetByID(id)
	if err != nil {
		tx.Rollback()
		return err
	}

	obj.UpdatedAt = time.Now()
	obj.DeletedAt = &obj.UpdatedAt

	if err := tx.Save(&obj).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (bim BillItemManager) EditAsync(id int, updateObj models.BillItem) error {
	tx := bim.DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	obj, err := bim.GetByID(id)
	if err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Model(&obj).Updates(map[string]interface{}{
		"name":       updateObj.Name,
		"qty":        updateObj.Qty,
		"price":      updateObj.Price,
		"subtotal":   updateObj.Subtotal,
		"tax":        updateObj.Tax,
		"service":    updateObj.Service,
		"discount":   updateObj.Discount,
		"updated_at": time.Now(),
	}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// obj was read before this transaction, don't undo a reorder that happened in between
	if err := tx.Omit("Position").Save(&obj).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (bim BillItemManager) DynamicCreate(id string, name string, price float64, quantity int) error {
	_, err := bim.CreateAsync(models.BillItem{
		BillId:   id,
		Name:     name,
		Qty:      int64(quantity),
		Price:    price,
		Subtotal: price * float64(quantity),
	})
	return err
}
