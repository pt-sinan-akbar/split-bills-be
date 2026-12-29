package manager

import (
	"errors"
	"fmt"
	"github.com/pt-sinan-akbar/dto"
	"github.com/pt-sinan-akbar/helpers"
	"github.com/pt-sinan-akbar/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"io"
	"math"
	"math/big"
	"mime/multipart"
	"slices"
	"sort"
	"strings"
	"time"
)

type BillManager struct {
	DB   *gorm.DB
	BIM  *BillItemManager
	BDM  *BillDataManager
	BMIM *BillMemberItemManager
	BMM  *BillMemberManager
	BOM  *BillOwnerManager
}

func NewBillManager(DB *gorm.DB, BIM *BillItemManager, BDM *BillDataManager, BMIM *BillMemberItemManager, BMM *BillMemberManager, BOM *BillOwnerManager) BillManager {
	return BillManager{DB, BIM, BDM, BMIM, BMM, BOM}
}

// CRUD

// inOrder loads the items or members of a bill in a fixed order, as Postgres returns them in any order after an update.
func inOrder(db *gorm.DB) *gorm.DB {
	return db.Where("deleted_at IS NULL").Order("position, id")
}

// nextPosition returns the position that puts a new item or member, whichever the model is, last in the bill.
func nextPosition(db *gorm.DB, model interface{}, billId string) (int64, error) {
	var position int64
	result := db.Model(model).Where("bill_id = ? AND deleted_at IS NULL", billId).Select("COALESCE(MAX(position), 0) + 1").Scan(&position)
	return position, result.Error
}

func (bm BillManager) GetAll() ([]models.Bill, error) {
	var obj []models.Bill
	result := bm.DB.Where("deleted_at IS NULL").Preload("BillData").Preload("BillOwner").Preload("BillItem", inOrder).Preload("BillMember", inOrder).Preload("BillMemberItem", "deleted_at IS NULL").Find(&obj)
	return obj, result.Error
}

func (bm BillManager) GetByID(id string) (models.Bill, error) {
	var obj models.Bill
	result := bm.DB.Where("id = ? AND deleted_at IS NULL", id).Preload("BillData").Preload("BillOwner").Preload("BillItem", inOrder).Preload("BillMember", inOrder).Preload("BillMemberItem", "deleted_at IS NULL").First(&obj)
	return obj, result.Error
}

func (bm BillManager) CreateAsync(bill models.Bill) (models.Bill, error) {
	generatedId, err := helpers.GenerateID()
	if err != nil {
		return models.Bill{}, fmt.Errorf("failed to generate id: %v", err)
	}
	bill.ID = generatedId
	// auto create bill data too if not given
	if bill.BillData == nil {
		bill.BillData = &models.BillData{
			BillId:    generatedId,
			StoreName: "",
			SubTotal:  0.0,
			Discount:  0.0,
			Tax:       0.0,
			Service:   0.0,
			Total:     0.0,
		}
	}
	for i := range bill.BillItem {
		bill.BillItem[i].Position = int64(i + 1)
	}
	for i := range bill.BillMember {
		bill.BillMember[i].Position = int64(i + 1)
	}
	result := bm.DB.Create(&bill)
	return bill, result.Error
}

func (bm BillManager) DeleteAsync(id string) error {
	tx := bm.DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	obj, err := bm.GetByID(id)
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

func (bm BillManager) EditAsync(id string, bill *models.Bill) error {
	tx := bm.DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	obj, err := bm.GetByID(id)
	if err != nil {
		tx.Rollback()
		return err
	}

	updateData := map[string]interface{}{
		"bill_owner_id": bill.BillOwnerId,
		"name":          bill.Name,
		"raw_image":     bill.RawImage,
		"updated_at":    time.Now(),
	}

	if err := tx.Model(&obj).Updates(updateData).Error; err != nil {
		tx.Rollback()
		return tx.Error
	}

	return tx.Commit().Error
}

// Business Logic

func (bm BillManager) SaveImage(image *multipart.FileHeader, id string) error {
	imageBytes, err := image.Open()
	if err != nil {
		return fmt.Errorf("failed to open image: %v", err)
	}
	defer func(imageBytes multipart.File) {
		err := imageBytes.Close()
		if err != nil {
			fmt.Println("failed to close image: ", err)
		}
	}(imageBytes)

	fileBytes, err := io.ReadAll(imageBytes)
	if err != nil {
		return fmt.Errorf("failed to read image: %v", err)
	}

	err2 := helpers.UploadFile(id, fileBytes)
	if err2 != nil {
		return err2
	}

	return nil
}

func (bm BillManager) UploadImageToPython(image *multipart.FileHeader, id string) error {
	//var bill models.Bill
	//bill.ID = id
	//bill.RawImage = id
	//
	//// send image to python
	//
	//// if response.Error != nil
	//// save bill to db
	//result := bm.DB.Create(&bill)
	//if result.Error != nil {
	//	return fmt.Errorf("failed to save bill: %v", result.Error)
	//}
	//// iterate over python response to create BillData and BillItem
	//
	return nil
}

func (bm BillManager) UploadBill(image *multipart.FileHeader) error {
	// generate id
	id, err := helpers.GenerateID()
	if err != nil {
		return err
	}
	fmt.Println("DONE GENERATING ID")

	// upload image to python
	if err := bm.UploadImageToPython(image, id); err != nil {
		return err
	}
	fmt.Println("DONE UPLOADING IMAGE TO PYTHON")

	// upload image to supabase
	if err := bm.SaveImage(image, id); err != nil {
		fmt.Println("ERROR UPLOADING IMAGE TO SUPABASE")
		fmt.Println("ID: ", id)
		return err
	}
	fmt.Println("DONE UPLOADING IMAGE TO SUPABASE")

	return nil
}

// NewScannedBill builds a bill, not saved yet, from the data read from a receipt. The items win over the subtotal and
// total on the receipt, as those are what the members end up paying for.
func (bm BillManager) NewScannedBill(data helpers.ExtractedBillData) models.Bill {
	bill := models.Bill{
		BillData: &models.BillData{
			StoreName: data.StoreName,
			Tax:       data.Tax,
			Service:   data.Service,
			Discount:  data.Discount,
			Rounding:  data.Rounding,
		},
	}
	for _, item := range data.Items {
		qty := item.Qty
		if qty <= 0 {
			qty = 1
		}
		price := item.Price
		if price == 0 {
			price = item.Subtotal / float64(qty)
		}
		price = fromCents(toCents(price))
		bill.BillItem = append(bill.BillItem, models.BillItem{
			Name:     item.Name,
			Qty:      qty,
			Price:    price,
			Subtotal: fromCents(toCents(price * float64(qty))),
		})
	}
	applyBillAmounts(&bill)
	return bill
}

// TODO: these dynamic shits isn't atomic, one failed operation will cause corrupted data
// TODO: also updated data can be not re-fetched if using pointer, the engineer is skill issue

func (bm BillManager) DynamicUpdateItem(billId string, itemId int, name string, price float64, quantity int) (models.Bill, error) {
	if _, err := bm.GetByID(billId); err != nil {
		return models.Bill{}, fmt.Errorf("failed to get bill: %v", err)
	}
	isOnlyNameChanged, err := bm.BIM.DynamicUpdateItem(itemId, name, price, quantity)
	if err != nil {
		return models.Bill{}, fmt.Errorf("failed to update item: %v", err)
	}
	if isOnlyNameChanged {
		updatedBill, err := bm.GetByID(billId)
		if err != nil {
			return models.Bill{}, fmt.Errorf("failed to get updated bill: %v", err)
		}
		return updatedBill, nil
	}
	return bm.recalculateBill(billId)
}

// DynamicUpdateData updates the tax, service, rounding and how they are shown, anything nil keeps its current value.
func (bm BillManager) DynamicUpdateData(id string, tax *float64, service *float64, rounding *float64, serviceFirst *bool, compoundCharge *bool) (models.Bill, error) {
	bill, err := bm.GetByID(id)
	if err != nil {
		return models.Bill{}, fmt.Errorf("failed to get bill: %v", err)
	}
	old := *bill.BillData
	if tax != nil {
		bill.BillData.Tax = *tax
	}
	if service != nil {
		bill.BillData.Service = *service
	}
	if rounding != nil {
		bill.BillData.Rounding = *rounding
	}
	if serviceFirst != nil && *serviceFirst != old.ServiceFirst {
		bill.BillData.ServiceFirst = *serviceFirst
		// it was about the other charge, so it has to be given again
		bill.BillData.CompoundCharge = false
	}
	if compoundCharge != nil {
		bill.BillData.CompoundCharge = *compoundCharge
	}
	if toCents(old.Tax) != toCents(bill.BillData.Tax) || toCents(old.Service) != toCents(bill.BillData.Service) || toCents(old.Rounding) != toCents(bill.BillData.Rounding) {
		return bm.saveBillAmounts(bill)
	}
	if old.ServiceFirst == bill.BillData.ServiceFirst && old.CompoundCharge == bill.BillData.CompoundCharge {
		return models.Bill{}, fmt.Errorf("failed to update data: no changes")
	}
	// only how the charges are shown has changed, so leave every amount as it is
	bill.BillData.Tax, bill.BillData.Service, bill.BillData.Rounding = old.Tax, old.Service, old.Rounding
	if err := bm.BDM.EditAsync(int(bill.BillData.ID), bill.BillData); err != nil {
		return models.Bill{}, fmt.Errorf("failed to update data: %v", err)
	}
	return bm.GetByID(id)
}

// ErrInvalidOrder means a new order does not hold exactly the items or members of the bill.
var ErrInvalidOrder = errors.New("order must hold every id of the bill exactly once")

// DynamicUpdateOrder saves a new order of the items and/or members, a nil list keeps the current order.
func (bm BillManager) DynamicUpdateOrder(billId string, itemIds []int64, memberIds []int64) (models.Bill, error) {
	err := bm.DB.Transaction(func(tx *gorm.DB) error {
		// lock the bill so two reorders at once can't mix, NO KEY as saving an item or member has to pass meanwhile
		var bill models.Bill
		if err := tx.Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).Where("id = ? AND deleted_at IS NULL", billId).First(&bill).Error; err != nil {
			return fmt.Errorf("failed to get bill: %w", err)
		}
		if err := savePositions(tx, &models.BillItem{}, billId, itemIds); err != nil {
			return fmt.Errorf("failed to update item order: %w", err)
		}
		if err := savePositions(tx, &models.BillMember{}, billId, memberIds); err != nil {
			return fmt.Errorf("failed to update member order: %w", err)
		}
		return nil
	})
	if err != nil {
		return models.Bill{}, err
	}
	return bm.GetByID(billId)
}

func savePositions(tx *gorm.DB, model interface{}, billId string, ids []int64) error {
	if ids == nil {
		return nil
	}
	var current []int64
	if err := tx.Model(model).Where("bill_id = ? AND deleted_at IS NULL", billId).Order("id").Pluck("id", &current).Error; err != nil {
		return err
	}
	sorted := slices.Clone(ids)
	slices.Sort(sorted)
	if !slices.Equal(sorted, current) {
		return ErrInvalidOrder
	}
	for i, id := range ids {
		if err := tx.Model(model).Where("id = ?", id).Update("position", i+1).Error; err != nil {
			return err
		}
	}
	return nil
}

func (bm BillManager) DynamicCreateItem(billId string, name string, price float64, quantity int) (models.Bill, error) {
	if _, err := bm.GetByID(billId); err != nil {
		return models.Bill{}, fmt.Errorf("failed to get bill: %v", err)
	}
	if err := bm.BIM.DynamicCreate(billId, name, price, quantity); err != nil {
		return models.Bill{}, fmt.Errorf("failed to create item: %v", err)
	}
	return bm.recalculateBill(billId)
}

func (bm BillManager) DynamicDeleteItem(billId string, itemId int) (models.Bill, error) {
	_, err := bm.GetByID(billId)
	if err != nil {
		return models.Bill{}, fmt.Errorf("failed to get bill: %v", err)
	}
	err = bm.BIM.DeleteAsync(itemId)
	if err != nil {
		return models.Bill{}, fmt.Errorf("failed to delete item: %v", err)
	}
	err = bm.BMIM.DeleteByItemId(itemId)
	if err != nil {
		return models.Bill{}, fmt.Errorf("failed to delete member items: %v", err)
	}
	return bm.recalculateBill(billId)
}

// recalculateBill must be called after the items of a bill changed. Tax and service keep their rate, or their
// amount when there is no subtotal to derive a rate from. Discount and rounding always keep their amount.
func (bm BillManager) recalculateBill(billId string) (models.Bill, error) {
	bill, err := bm.GetByID(billId)
	if err != nil {
		return models.Bill{}, fmt.Errorf("failed to get bill: %v", err)
	}
	oldSubtotal := bill.BillData.SubTotal
	newSubtotal := itemsSubtotal(bill.BillItem)
	if oldSubtotal > 0 && newSubtotal > 0 {
		bill.BillData.Tax *= newSubtotal / oldSubtotal
		bill.BillData.Service *= newSubtotal / oldSubtotal
	}
	return bm.saveBillAmounts(bill)
}

// saveBillAmounts recalculates the amounts of the bill and its items from the bill level amounts, then saves them.
func (bm BillManager) saveBillAmounts(bill models.Bill) (models.Bill, error) {
	applyBillAmounts(&bill)
	if err := bm.BDM.EditAsync(int(bill.BillData.ID), bill.BillData); err != nil {
		return models.Bill{}, fmt.Errorf("failed to update data: %v", err)
	}
	for _, item := range bill.BillItem {
		if err := bm.BIM.EditAsync(int(item.ID), item); err != nil {
			return models.Bill{}, fmt.Errorf("failed to update item: %v", err)
		}
	}
	updatedBill, err := bm.GetByID(bill.ID)
	if err != nil {
		return models.Bill{}, fmt.Errorf("failed to get updated bill: %v", err)
	}
	return updatedBill, nil
}

// applyBillAmounts sets the bill's subtotal and total, and splits its tax, service and discount over the items.
func applyBillAmounts(bill *models.Bill) {
	data := bill.BillData
	data.SubTotal = itemsSubtotal(bill.BillItem)
	data.Tax = fromCents(toCents(data.Tax))
	data.Service = fromCents(toCents(data.Service))
	data.Discount = fromCents(toCents(math.Abs(data.Discount)))
	data.Rounding = fromCents(toCents(data.Rounding))
	data.Total = fromCents(toCents(data.SubTotal) + toCents(data.Tax) + toCents(data.Service) - toCents(data.Discount) + toCents(data.Rounding))

	taxes := distributeOverItems(data.Tax, bill.BillItem)
	services := distributeOverItems(data.Service, bill.BillItem)
	discounts := distributeOverItems(data.Discount, bill.BillItem)
	for i := range bill.BillItem {
		bill.BillItem[i].Tax = taxes[i]
		bill.BillItem[i].Service = services[i]
		bill.BillItem[i].Discount = discounts[i]
	}
}

func itemsSubtotal(items []models.BillItem) float64 {
	var subtotal int64
	for _, item := range items {
		subtotal += toCents(item.Subtotal)
	}
	return fromCents(subtotal)
}

// distributeOverItems splits a bill level amount over the items in proportion to their subtotal.
// The shares are in the order of the items and always add up to the amount.
func distributeOverItems(amount float64, items []models.BillItem) []float64 {
	// go by ID whatever the order of the items is, to always give the same item the same share
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return items[order[a]].ID < items[order[b]].ID })

	weights := make([]int64, len(items))
	for i, index := range order {
		weights[i] = toCents(items[index].Subtotal)
	}
	shares := make([]float64, len(items))
	for i, share := range distributeCents(toCents(amount), weights) {
		shares[order[i]] = fromCents(share)
	}
	return shares
}

// distributeCents splits total in proportion to the weights using the largest remainder method, so the shares always
// add up to total. Total may be negative. It is split evenly when the weights add up to nothing.
func distributeCents(total int64, weights []int64) []int64 {
	if len(weights) == 0 {
		return nil
	}
	var weightSum int64
	for _, weight := range weights {
		weightSum += weight
	}
	if weightSum <= 0 {
		even := make([]int64, len(weights))
		for i := range even {
			even[i] = 1
		}
		weights = even
		weightSum = int64(len(weights))
	}

	shares := make([]int64, len(weights))
	remainders := make([]int64, len(weights))
	order := make([]int, len(weights))
	left := total
	for i, weight := range weights {
		// big.Int because total * weight can overflow int64, DivMod rounds down so the remainder is never negative
		share, remainder := new(big.Int), new(big.Int)
		share.Mul(big.NewInt(total), big.NewInt(weight)).DivMod(share, big.NewInt(weightSum), remainder)
		shares[i], remainders[i], order[i] = share.Int64(), remainder.Int64(), i
		left -= shares[i]
	}
	sort.SliceStable(order, func(a, b int) bool { return remainders[order[a]] > remainders[order[b]] })
	for i := int64(0); i < left; i++ {
		shares[order[i]]++
	}
	return shares
}

// splitItemAmount splits an amount of an item over the members assigned to it, by quantity or equally when they have none.
// The shares are whole cents that add up to the amount, minus the part of any quantity that is not assigned to a member.
func splitItemAmount(amount float64, item models.BillItem, memberItems []models.BillMemberItem) map[int]float64 {
	var assigned []models.BillMemberItem
	for _, mi := range memberItems {
		if mi.BillItemId == int(item.ID) && mi.DeletedAt == nil {
			assigned = append(assigned, mi)
		}
	}
	// same as distributeOverItems, always give the same member the same share
	sort.Slice(assigned, func(a, b int) bool { return assigned[a].BillMemberId < assigned[b].BillMemberId })

	weights := make([]int64, len(assigned))
	unassignedQty := item.Qty
	for i, mi := range assigned {
		if mi.Quantity == nil {
			weights[i] = 1
			unassignedQty = 0
		} else {
			weights[i] = *mi.Quantity
			unassignedQty -= *mi.Quantity
		}
	}
	if unassignedQty > 0 {
		weights = append(weights, unassignedQty)
	}
	shares := distributeCents(toCents(amount), weights)
	memberShares := make(map[int]float64)
	for i, mi := range assigned {
		memberShares[mi.BillMemberId] = fromCents(shares[i])
	}
	return memberShares
}

func toCents(amount float64) int64 {
	return int64(math.Round(amount * 100))
}

func fromCents(cents int64) float64 {
	return float64(cents) / 100
}

func (bm BillManager) DynamicDeleteMember(billId string, memberId int) error {
	// ini bisa diubah, tujuannya buat ngecek aja ada billnya atau ngga
	_, err := bm.GetByID(billId)
	if err != nil {
		return fmt.Errorf("failed to get bill: %v", err)
	}
	err = bm.BMM.DeleteAsync(memberId)
	if err != nil {
		return fmt.Errorf("failed to delete member: %v", err)
	}
	err = bm.BMIM.DeleteByMemberId(memberId)
	if err != nil {
		return fmt.Errorf("failed to delete member items: %v", err)
	}
	return nil
}

func (bm BillManager) UpsertOwner(billId string, req models.BillOwner) (models.BillOwner, error) {
	owner := models.BillOwner{}
	bill, err := bm.GetByID(billId)
	if err != nil {
		return models.BillOwner{}, fmt.Errorf("failed to get bill: %v", err)
	}
	if req.ID == 0 {
		req.ID = 0
		owner, err = bm.BOM.CreateAsync(req)
		if err != nil {
			return owner, fmt.Errorf("failed to create owner: %v", err)
		}
		bill.BillOwnerId = &owner.ID
		if err := bm.EditAsync(billId, &bill); err != nil {
			return owner, fmt.Errorf("failed to update bill with new owner: %v", err)
		}
	} else {
		owner, err = bm.BOM.EditAsync(int(req.ID), req)
		if err != nil {
			return owner, fmt.Errorf("failed to edit owner: %v", err)
		}
	}
	return owner, nil
}

func (bm BillManager) UpsertMemberItems(billId string, memberItems []models.BillMemberItem) (models.Bill, error) {
	err := bm.BMIM.UpsertMany(memberItems)
	if err != nil {
		return models.Bill{}, fmt.Errorf("failed to upsert member items: %v", err)
	}
	bill, err := bm.GetByID(billId)
	if err != nil {
		return models.Bill{}, fmt.Errorf("failed to get bill: %v", err)
	}
	return bill, nil
}

func (bm BillManager) ValidateBill(billId string) (error, error) {
	bill, err := bm.GetByID(billId)
	if err != nil {
		return nil, fmt.Errorf("failed to get bill: %v", err)
	}
	// can be extended to check other things like if bill is empty, or if items are empty, etc.
	err = bm.validateMemberItemQty(bill)
	if err != nil {
		return err, nil
	}
	err = bm.validateData(bill)
	if err != nil {
		return err, nil
	}
	return nil, nil
}

func (bm BillManager) validateMemberItemQty(bill models.Bill) error {
	// below is vibe coded, but it's correct tho
	// Map to track allocated quantities per item
	allocatedQty := make(map[int64]int64)
	// Count members using each item (for null quantity cases)
	memberCount := make(map[int]int)
	// Track items with explicitly set quantities
	itemsWithExplicitQty := make(map[int]bool)

	// Count members and track explicit allocations
	for _, memberItem := range bill.BillMemberItem {
		if memberItem.DeletedAt == nil {
			if memberItem.Quantity != nil {
				allocatedQty[int64(memberItem.BillItemId)] += *memberItem.Quantity
				itemsWithExplicitQty[memberItem.BillItemId] = true
			} else {
				// Count this member for equal splitting
				memberCount[memberItem.BillItemId]++
			}
		}
	}

	// Check if allocated quantities match item quantities
	var errors []string
	for _, item := range bill.BillItem {
		itemID := int(item.ID)

		// Skip check if item has a mixture of null and non-null quantities
		if itemsWithExplicitQty[itemID] && memberCount[itemID] > 0 {
			errors = append(errors,
				fmt.Sprintf("%s has mixed allocation (both per person and equal split)", item.Name))
			continue
		}

		totalAllocated := allocatedQty[item.ID]

		// If using equal splitting (all null quantities)
		if !itemsWithExplicitQty[itemID] && memberCount[itemID] > 0 {
			// This is valid - members will split equally
			continue
		}

		// If using explicit quantities, ensure they match
		if totalAllocated != item.Qty {
			errors = append(errors,
				fmt.Sprintf("%s (allocated: %d, total: %d)",
					item.Name, totalAllocated, item.Qty))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("item allocation issues: %s", strings.Join(errors, ", "))
	}
	return nil
}

func (bm BillManager) validateData(bill models.Bill) error {
	errorPrefix := "data issues: "
	taxExist := bill.BillData.Tax != 0
	serviceExist := bill.BillData.Service != 0
	discountExist := bill.BillData.Discount != 0
	var totalTaxItems, totalServiceItems, totalDiscountItems int64
	for _, item := range bill.BillItem {
		totalTaxItems += toCents(item.Tax)
		totalServiceItems += toCents(item.Service)
		totalDiscountItems += toCents(item.Discount)
	}
	// bills saved before the shares were made to add up can be off by the rounding of each item
	tolerance := int64(len(bill.BillItem))
	mismatch := func(a int64, b int64) bool {
		return a-b > tolerance || b-a > tolerance
	}
	if taxExist && mismatch(totalTaxItems, toCents(bill.BillData.Tax)) {
		return fmt.Errorf("%s mismatch between total tax from items (%f) and bill data tax (%f)", errorPrefix, fromCents(totalTaxItems), bill.BillData.Tax)
	}
	if serviceExist && mismatch(totalServiceItems, toCents(bill.BillData.Service)) {
		return fmt.Errorf("%s mismatch between total service from items (%f) and bill data service (%f)", errorPrefix, fromCents(totalServiceItems), bill.BillData.Service)
	}
	if discountExist && mismatch(totalDiscountItems, toCents(bill.BillData.Discount)) {
		return fmt.Errorf("%s mismatch between total discount from items (%f) and bill data discount (%f)", errorPrefix, fromCents(totalDiscountItems), bill.BillData.Discount)
	}
	calculatedSubTotal := bill.BillData.Total - bill.BillData.Tax - bill.BillData.Service + bill.BillData.Discount - bill.BillData.Rounding
	if mismatch(toCents(bill.BillData.SubTotal), toCents(calculatedSubTotal)) {
		return fmt.Errorf("%s bill data sub total (%f) does not match calculated total (%f)",
			errorPrefix, bill.BillData.SubTotal, calculatedSubTotal)
	}
	return nil
}

func (bm BillManager) FinalizeBill(billId string) error {
	bill, err := bm.GetByID(billId)
	if err != nil {
		return fmt.Errorf("failed to get bill: %v", err)
	}
	// Create a map to track member's owed amounts
	memberTotal := make(map[int]float64)
	roundings := distributeOverItems(bill.BillData.Rounding, bill.BillItem)

	// Process each item to calculate member costs
	for i, item := range bill.BillItem {
		if item.DeletedAt != nil {
			continue // Skip deleted items
		}
		// Find all non-deleted member items for this item
		var memberItems []models.BillMemberItem
		for _, mi := range bill.BillMemberItem {
			if mi.BillItemId == int(item.ID) && mi.DeletedAt == nil {
				memberItems = append(memberItems, mi)
			}
		}

		if len(memberItems) == 0 {
			return fmt.Errorf("item %s having no member assigned, err: %v", item.Name, err)
		}

		// split per person
		memberQty := make(map[int]int64)
		// split equal
		memberEqualAssigned := make(map[int]bool)

		for _, mi := range memberItems {
			if mi.Quantity != nil {
				memberQty[mi.BillMemberId] += *mi.Quantity
			} else {
				memberEqualAssigned[mi.BillMemberId] = true
			}
		}

		// if both explicit and null quantities exist, reject
		if len(memberQty) > 0 && len(memberEqualAssigned) > 0 {
			return fmt.Errorf("item %s has mixed allocation (both explicit and equal split), err: %v", item.Name, err)
		}

		for memberId, qty := range memberQty {
			if qty <= 0 {
				return fmt.Errorf("item %s has member %d with non-positive quantity %d, err: %v", item.Name, memberId, qty, err)
			}
		}

		// Distribute owed amounts to each member, split the same way as in the summary so both show the same total
		for _, amount := range []float64{item.Subtotal, item.Tax, item.Service, -item.Discount, roundings[i]} {
			for memberId, owed := range splitItemAmount(amount, item, memberItems) {
				memberTotal[memberId] += owed
			}
		}
	}

	// Update each member's PriceOwe field
	for _, member := range bill.BillMember {
		if member.DeletedAt != nil {
			continue
		}

		memberID := int(member.ID)
		owed := memberTotal[memberID]
		member.PriceOwe = &owed
		if _, err := bm.BMM.EditAsync(memberID, member); err != nil {
			return fmt.Errorf("failed to update member %d: %v", memberID, err)
		}
	}

	return nil
}

func (bm BillManager) GetBillSummary(billId string) (dto.BillSummary, error) {
	bill, err := bm.GetByID(billId)
	if err != nil {
		return dto.BillSummary{}, fmt.Errorf("failed to get bill: %v", err)
	}
	var summary dto.BillSummary
	summary.BillId = bill.ID
	summary.Name = bill.Name
	summary.Contact.Name = bill.BillOwner.Name
	summary.Contact.Contact = bill.BillOwner.Contact
	summary.Contact.BankAccount = bill.BillOwner.BankAccount
	summary.Members = bm.loadSummaryMembers(bill)

	return summary, nil
}

func (bm BillManager) loadSummaryMembers(bill models.Bill) []dto.BillSummaryMember {
	var members []dto.BillSummaryMember
	for _, member := range bill.BillMember {
		if member.DeletedAt != nil {
			continue // Skip deleted members
		}
		var summaryMember dto.BillSummaryMember
		summaryMember.Name = member.Name
		summaryMember.PriceOwe = member.PriceOwe
		summaryMember.BillItems = bm.loadSummaryItems(bill, member.ID)
		members = append(members, summaryMember)
	}
	return members
}

func (bm BillManager) loadSummaryItems(bill models.Bill, memberId int64) []dto.BillSummaryItem {
	var items []dto.BillSummaryItem
	itemsOwned := make(map[int]int64)
	for _, memberItem := range bill.BillMemberItem {
		if memberItem.BillMemberId == int(memberId) && memberItem.DeletedAt == nil {
			if memberItem.Quantity != nil {
				itemsOwned[memberItem.BillItemId] += *memberItem.Quantity
			} else {
				itemsOwned[memberItem.BillItemId] = 0
			}
		}
	}
	roundings := distributeOverItems(bill.BillData.Rounding, bill.BillItem)
	for i, item := range bill.BillItem {
		if item.DeletedAt != nil {
			continue // Skip deleted items
		}
		// also continue if item not owned by member
		if _, ok := itemsOwned[int(item.ID)]; !ok {
			continue
		}
		var summaryItem dto.BillSummaryItem
		summaryItem.Name = item.Name
		summaryItem.Qty = itemsOwned[int(item.ID)]
		memberShare := func(amount float64) float64 {
			return splitItemAmount(amount, item, bill.BillMemberItem)[int(memberId)]
		}
		summaryItem.Price = memberShare(item.Subtotal)
		summaryItem.Tax = memberShare(item.Tax)
		summaryItem.Service = memberShare(item.Service)
		summaryItem.Discount = 0 - memberShare(-item.Discount) // not -memberShare, that turns 0 into -0
		summaryItem.Rounding = memberShare(roundings[i])
		summaryItem.Total = fromCents(toCents(summaryItem.Price + summaryItem.Tax + summaryItem.Service - summaryItem.Discount + summaryItem.Rounding))
		items = append(items, summaryItem)
	}
	return items
}
