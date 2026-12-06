package invoice

import (
	invoicedto "dbobackend/internal/dto/invoice"
	"dbobackend/internal/middleware"
	invoicesvc "dbobackend/internal/service/invoice"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/helloirfanaditya/go-response"
)

type Handler struct {
	service invoicesvc.InvoiceService
}

func NewHandler(service invoicesvc.InvoiceService) *Handler {
	return &Handler{service}
}

// Detail godoc
// @Summary  Get invoice detail
// @Tags     invoices
// @Produce  json
// @Security BearerAuth
// @Param    id   path  string  true  "Invoice ID"
// @Success  200  {object}  invoicedto.InvoiceResponse
// @Failure  401  {object}  common.ErrorBody
// @Failure  403  {object}  common.ErrorBody
// @Failure  404  {object}  common.ErrorBody
// @Failure  422  {object}  common.ErrorBody
// @Router   /invoice/detail/{id} [get]
func (h *Handler) Detail(c *gin.Context) {
	var uri invoicedto.InvoiceUri
	if err := c.ShouldBindUri(&uri); err != nil {
		response.Validation(c, &uri, err)
		return
	}

	id, _ := uuid.Parse(uri.ID)
	userID, _ := middleware.CurrentUserID(c)

	r, err := h.service.Detail(c.Request.Context(), id, userID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, invoicedto.NewInvoiceResponse(r))
}

// Update godoc
// @Summary  Update PENDING invoice (description and/or dueDate)
// @Tags     invoices
// @Accept   json
// @Produce  json
// @Security BearerAuth
// @Param    id    path  string                         true  "Invoice ID"
// @Param    body  body  invoicedto.UpdateInvoiceRequest  true  "Partial update"
// @Success  200   {object}  invoicedto.InvoiceResponse
// @Failure  401   {object}  common.ErrorBody
// @Failure  403   {object}  common.ErrorBody
// @Failure  404   {object}  common.ErrorBody
// @Failure  409   {object}  common.ErrorBody
// @Failure  422   {object}  common.ErrorBody
// @Router   /invoice/update/{id} [POST]
func (h *Handler) Update(c *gin.Context) {
	var uri invoicedto.InvoiceUri
	if err := c.ShouldBindUri(&uri); err != nil {
		response.Validation(c, &uri, err)
		return
	}

	var input invoicedto.UpdateInvoiceRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	userID, _ := middleware.CurrentUserID(c)
	id, _ := uuid.Parse(uri.ID)

	if err := h.service.Update(c.Request.Context(), id, userID, input); err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, nil)
}

// List godoc
// @Summary  List my invoices
// @Tags     invoices
// @Produce  json
// @Security BearerAuth
// @Param    status   query  string  false  "PENDING, PAID, or EXPIRED"
// @Param    search   query  string  false  "Search invoice number or description"
// @Param    from     query  string  false  "YYYY-MM-DD, inclusive"
// @Param    to       query  string  false  "YYYY-MM-DD, inclusive"
// @Param    page     query  int     false  "Page"      default(1)
// @Param    perPage  query  int     false  "Per page"  default(10)
// @Success  200      {object}  []invoicedto.InvoiceResponse
// @Failure  401      {object}  common.ErrorBody
// @Failure  403      {object}  common.ErrorBody
// @Failure  422      {object}  common.ErrorBody
// @Router   /invoice/list [get]
func (h *Handler) List(c *gin.Context) {
	var filter invoicedto.InvoiceListQuery
	if err := c.ShouldBindQuery(&filter); err != nil {
		response.Validation(c, &filter, err)
		return
	}

	authID, _ := middleware.CurrentUserID(c)

	resp, total, err := h.service.List(c.Request.Context(), authID, filter)
	if err != nil {
		response.Error(c, err)
	}

	response.Paginate(
		c,
		invoicedto.NewInvoicesResponse(resp),
		response.Meta{
			Page:    filter.Page,
			PerPage: filter.Limit,
			Total:   total,
		},
	)
}

// Create godoc
// @Summary  Create invoice
// @Tags     invoices
// @Accept   json
// @Produce  json
// @Security BearerAuth
// @Param    body  body      invoicedto.InvoiceCreateRequest  true  "Invoice payload"
// @Success  201   {object}  invoicedto.InvoiceResponse
// @Failure  401   {object}  common.ErrorBody
// @Failure  403   {object}  common.ErrorBody
// @Failure  422   {object}  common.ErrorBody
// @Router   /invoice/create [post]
func (h *Handler) Create(c *gin.Context) {
	var input invoicedto.InvoiceCreateRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	authCtx, _ := middleware.CurrentUser(c)

	if err := h.service.CreateInvoice(
		c.Request.Context(),
		authCtx,
		input,
	); err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, nil)
}
