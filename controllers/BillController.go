package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/pt-sinan-akbar/helpers"
	"github.com/pt-sinan-akbar/manager"
	"github.com/pt-sinan-akbar/models"
	"gorm.io/gorm"
)

type BillController struct {
	BM *manager.BillManager
}

func NewBillController(billManager *manager.BillManager) BillController {
	return BillController{billManager}
}

// CRUD punya maul

// GetAllBills godoc
//
//		@Summary		Get all bills
//		@Description	Get all Bills from table
//		@Tags			bills
//		@Produce		json
//		@Success		200	{array}		models.Bill
//		@Failure		404	{object}	helpers.ErrResponse "Page not found"
//	 	@Failure		500	{object}	helpers.ErrResponse "Internal Server Error: Server failed to process the request"
//		@Router			/bills [get]
func (bc BillController) GetAll(c *gin.Context) {
	obj, err := bc.BM.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, obj)
}

// GetBillByID godoc
//
//	@Summary		Get a bill by ID
//	@Description	Get bill by ID
//	@Tags			bills
//	@Produce		json
//	@Param			id	path		string	true	"data"
//	@Success		200	{object}	models.Bill
//	@Failure		404	{object}	helpers.ErrResponse "Page not found"
//	@Failure		500	{object}	helpers.ErrResponse "Internal Server Error: Server failed to process the request"
//	@Router			/bills/{id} [get]
func (bc BillController) GetByID(c *gin.Context) {
	id := c.Param("id")
	obj, err := bc.BM.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, helpers.ErrResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, obj)
}

// CreateBill godoc
//
//	@Summary		Create a new bill
//	@Description	Create a new bill
//	@Tags			bills
//	@Accept			json
//	@Produce		json
//	@Param			data	body	models.Bill	true	"data"
//	@Success		201	{object}	models.Bill
//	@Failure		400	{object}	helpers.ErrResponse
//	@Failure		404	{object}	helpers.ErrResponse "Page not found"
//	@Failure		500	{object}	helpers.ErrResponse "Internal Server Error: Server failed to process the request"
//	@Router			/bills [post]
func (bc BillController) CreateAsync(c *gin.Context) {
	var obj models.Bill
	if err := c.ShouldBindJSON(&obj); err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: err.Error()})
		return
	}
	bill, err := bc.BM.CreateAsync(obj)
	if err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, bill)
}

// DeleteBill godoc
//
//	@Summary		Delete a bill by ID
//	@Description	Delete bill by ID
//	@Tags			bills
//	@Produce		json
//	@Param			id	path		string	true	"data"
//	@Success		200	{object}	helpers.ErrResponse
//	@Failure		404	{object}	helpers.ErrResponse "Page not found"
//	@Failure		500	{object}	helpers.ErrResponse "Internal Server Error: Server failed to process the request"
//	@Router			/bills/{id} [delete]
func (bc BillController) DeleteAsync(c *gin.Context) {
	id := c.Param("id")

	if _, err := bc.BM.GetByID(id); err != nil {
		c.JSON(http.StatusNotFound, helpers.ErrResponse{Message: err.Error()})
		return
	}

	if err := bc.BM.DeleteAsync(id); err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, helpers.ErrResponse{Message: "Successfully deleted record"})
}

// UpdateBill godoc
//
//	@Summary		Update a bill by ID
//	@Description	Update bill by ID
//	@Tags			bills
//	@Produce		json
//	@Param			id		path		string		true	"data"
//	@Param			data	body		models.Bill	true	"data"
//	@Success		200		{object}	models.Bill
//	@Failure		404	{object}	helpers.ErrResponse "Page not found"
//	@Failure		500	{object}	helpers.ErrResponse "Internal Server Error: Server failed to process the request"
//	@Router			/bills/{id} [put]
func (bc BillController) EditAsync(c *gin.Context) {
	id := c.Param("id")

	var updatedObj models.Bill
	if err := c.ShouldBindJSON(&updatedObj); err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: err.Error()})
		return
	}

	if err := bc.BM.EditAsync(id, &updatedObj); err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedObj)
}

// Business Logic

// UploadImage godoc
//
//	@Summary		Upload image
//	@Description	Upload image
//	@Tags			bills
//	@Accept			multipart/form-data
//	@Produce		json
//	@Param			image	formData	file	true	"image"
//	@Success		200	{object}	helpers.ErrResponse
//	@Failure		400	{object}	helpers.ErrResponse
//	@Failure		404	{object}	helpers.ErrResponse "Page not found"
//	@Failure		500	{object}	helpers.ErrResponse "Internal Server Error: Server failed to process the request"
//	@Router			/bills/upload [post]
func (bc BillController) UploadImage(c *gin.Context) {
	image, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: err.Error()})
		return
	}

	if err := bc.BM.UploadBill(image); err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully uploaded image"})
}

func (bc BillController) DynamicUpdateData(c *gin.Context) {
	var req struct {
		Tax            *float64 `json:"tax"`
		Service        *float64 `json:"service"`
		Rounding       *float64 `json:"rounding"`
		ServiceFirst   *bool    `json:"service_first"`
		CompoundCharge *bool    `json:"compound_charge"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: err.Error()})
		return
	}
	billId := c.Param("id")
	// deny request with negative values, except for rounding as it can go down
	if (req.Tax != nil && *req.Tax < 0) || (req.Service != nil && *req.Service < 0) {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "no negative values, ok?"})
		return
	}
	// update tax/service/rounding, btw these can be zero so no validation
	updatedBill, err := bc.BM.DynamicUpdateData(billId, req.Tax, req.Service, req.Rounding, req.ServiceFirst, req.CompoundCharge)
	if err != nil {
		if err.Error() == "failed to update data: no changes" {
			c.JSON(http.StatusAccepted, gin.H{"message": "no changes detected"})
			return
		}
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, updatedBill)
	return
}

func (bc BillController) DynamicUpdateOrder(c *gin.Context) {
	var req struct {
		ItemIds   []int64 `json:"item_ids"`
		MemberIds []int64 `json:"member_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: err.Error()})
		return
	}
	if req.ItemIds == nil && req.MemberIds == nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "item_ids or member_ids is required"})
		return
	}
	updatedBill, err := bc.BM.DynamicUpdateOrder(c.Param("id"), req.ItemIds, req.MemberIds)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, manager.ErrInvalidOrder) {
			status = http.StatusBadRequest
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			status = http.StatusNotFound
		}
		c.JSON(status, helpers.ErrResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, updatedBill)
}

func (bc BillController) DynamicUpdateItem(c *gin.Context) {
	var req struct {
		Name     string  `json:"name"`
		Price    float64 `json:"price"`
		Quantity int     `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: err.Error()})
		return
	}
	billId := c.Param("id")
	itemId, err := strconv.Atoi(c.Param("item_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "wtf is this item_id"})
		return
	}
	// deny request with negative values
	if req.Price < 0 || req.Quantity < 0 {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "no negative values, ok?"})
		return
	}
	// update item
	if itemId != 0 && req.Quantity != 0 {
		updatedBill, err := bc.BM.DynamicUpdateItem(billId, itemId, req.Name, req.Price, req.Quantity)
		if err != nil {
			if err.Error() == "failed to update item: no changes detected" {
				c.JSON(http.StatusAccepted, gin.H{"message": "no changes detected"})
				return
			}
			c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, updatedBill)
		return
	}
	// if itemId or quantity is zero, return error
	c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "where is the item_id or quantity la u stupid or what?"})
	return
}

func (bc BillController) DynamicCreateItem(c *gin.Context) {
	var req struct {
		Name     string  `json:"name"`
		Price    float64 `json:"price"`
		Quantity int     `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: err.Error()})
		return
	}
	billId := c.Param("id")
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "where is the name la u stupid or what?"})
		return
	}
	// update item
	if req.Price > 0 && req.Quantity > 0 {
		updatedBill, err := bc.BM.DynamicCreateItem(billId, req.Name, req.Price, req.Quantity)
		if err != nil {
			c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
			return
		}
		c.JSON(http.StatusCreated, updatedBill)
		return
	}
	// if itemId or quantity is zero, return error
	c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "bad price or quantity, pls recheck your request"})
	return
}

func (bc BillController) DynamicDeleteItem(c *gin.Context) {
	billId := c.Param("id")
	itemId, err := strconv.Atoi(c.Param("item_id"))
	if err != nil || itemId <= 0 {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "wtf is this item_id"})
		return
	}
	updatedBill, err := bc.BM.DynamicDeleteItem(billId, itemId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, updatedBill)
}

func (bc BillController) DynamicDeleteMember(c *gin.Context) {
	billId := c.Param("id")
	memberId, err := strconv.Atoi(c.Param("member_id"))
	if err != nil || memberId <= 0 {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "wtf is this member_id"})
		return
	}
	if err := bc.BM.DynamicDeleteMember(billId, memberId); err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, helpers.ErrResponse{Message: "Successfully deleted member from bill"})
}

func (bc BillController) UpsertOwner(c *gin.Context) {
	billId := c.Param("id")
	var req models.BillOwner
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: err.Error()})
		return
	}
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "Name is required"})
		return
	}
	owner, err := bc.BM.UpsertOwner(billId, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, owner)
}

func (bc BillController) UpsertMemberItems(c *gin.Context) {
	billId := c.Param("id")
	var memberItems []models.BillMemberItem

	if err := c.ShouldBindJSON(&memberItems); err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: err.Error()})
		return
	}
	for _, item := range memberItems {
		if item.BillId != billId {
			c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "why are you trying to update member items for a different bill?"})
			return
		}
	}
	bill, err := bc.BM.UpsertMemberItems(billId, memberItems)
	if err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, bill)
}

func (bc BillController) ValidateBill(c *gin.Context) {
	billId := c.Param("id")
	if billId == "" {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "bill id is required"})
		return
	}
	validationError, serverError := bc.BM.ValidateBill(billId)
	if validationError != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: validationError.Error()})
		return
	}
	if serverError != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: serverError.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "bill is valid"})
}

func (bc BillController) FinalizeBill(c *gin.Context) {
	billId := c.Param("id")
	if billId == "" {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "bill id is required"})
		return
	}
	err := bc.BM.FinalizeBill(billId)
	if err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "bill finalized successfully"})
}

func (bc BillController) GetBillSummary(c *gin.Context) {
	billId := c.Param("id")
	if billId == "" {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "bill id is required"})
		return
	}
	summary, err := bc.BM.GetBillSummary(billId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, summary)
}

// ExtractBillData godoc
//
//	@Summary		Extract bill data from image
//	@Description	Upload an image, extract data using Gemini, and create a bill
//	@Tags			bills
//	@Accept			multipart/form-data
//	@Produce		json
//	@Param			name	formData	string	true	"Bill Name"
//	@Param			image	formData	file	true	"Bill Image"
//	@Success		200		{object}	models.Bill
//	@Failure		400		{object}	helpers.ErrResponse
//	@Failure		500		{object}	helpers.ErrResponse
//	@Router			/bills/extract-bill-data [post]
func (bc BillController) ExtractBillData(c *gin.Context) {
	name := c.PostForm("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "name is required"})
		return
	}

	image, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, helpers.ErrResponse{Message: "image is required"})
		return
	}

	geminiHelper := helpers.NewGeminiHelper()
	extractedData, err := geminiHelper.ExtractBillData(image)
	if err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: "failed to extract data: " + err.Error()})
		return
	}

	bill := bc.BM.NewScannedBill(extractedData)
	bill.Name = name
	bill.RawImage = &image.Filename

	// Create bill in DB
	createdBill, err := bc.BM.CreateAsync(bill)
	if err != nil {
		c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: "failed to create bill: " + err.Error()})
		return
	}

	// TODO: do we really need to store the iamge?
	// if err := bc.BM.SaveImage(image, createdBill.ID); err != nil {
	// 	c.JSON(http.StatusInternalServerError, helpers.ErrResponse{Message: "failed to save image: " + err.Error()})
	// 	return
	// }

	c.JSON(http.StatusOK, createdBill)
}
