package refund

import (
	refunddto "dbobackend/internal/dto/refund"
	"dbobackend/internal/middleware"
	"dbobackend/internal/model"
	refundsvc "dbobackend/internal/service/refund"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/helloirfanaditya/go-response"
)

type Handler struct {
	service refundsvc.RefundService
}

func NewHandler(service refundsvc.RefundService) *Handler {
	return &Handler{service: service}
}

// RequestRefund godoc
// @Summary  Merchant: request full refund of a paid invoice
// @Tags     refunds
// @Accept   json
// @Produce  json
// @Security BearerAuth
// @Param    body  body      refunddto.RefundRequestRequest  true  "Refund payload"
// @Success  201   {object}  refunddto.RefundResponse
// @Failure  401   {object}  common.ErrorBody
// @Failure  403   {object}  common.ErrorBody
// @Failure  404   {object}  common.ErrorBody
// @Failure  409   {object}  common.ErrorBody
// @Failure  422   {object}  common.ErrorBody
// @Router   /refunds/request [post]
func (h *Handler) RequestRefund(c *gin.Context) {
	var input refunddto.RefundRequestRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	merchantID, _ := middleware.CurrentUserID(c)
	invoiceID, _ := uuid.Parse(input.InvoiceID)

	rf, err := h.service.RequestRefund(c.Request.Context(), refundsvc.RequestRefundInput{
		MerchantID: merchantID,
		InvoiceID:  invoiceID,
		Reason:     input.Reason,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, refunddto.NewRefundResponse(rf))
}

// ListRefunds godoc
// @Summary  Merchant: list my refunds
// @Tags     refunds
// @Produce  json
// @Security BearerAuth
// @Param    page     query  int  false  "Page"      default(1)
// @Param    perPage  query  int  false  "Per page"  default(10)
// @Success  200      {object}  []refunddto.RefundResponse
// @Failure  401      {object}  common.ErrorBody
// @Failure  403      {object}  common.ErrorBody
// @Failure  422      {object}  common.ErrorBody
// @Router   /refunds [get]
func (h *Handler) ListRefunds(c *gin.Context) {
	var query refunddto.RefundListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Validation(c, &query, err)
		return
	}

	merchantID, _ := middleware.CurrentUserID(c)

	items, total, err := h.service.ListRefunds(c.Request.Context(), merchantID, query.Page, query.PerPage)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginate(c, refunddto.NewRefundsResponse(items), response.Meta{
		Page:    query.Page,
		PerPage: query.PerPage,
		Total:   total,
	})
}

// ApproveRefund godoc
// @Summary  Admin: approve REQUESTED refund
// @Tags     admin-refunds
// @Produce  json
// @Security BearerAuth
// @Param    id  path  string  true  "Refund ID"
// @Success  200  {object}  refunddto.RefundResponse
// @Failure  401  {object}  common.ErrorBody
// @Failure  403  {object}  common.ErrorBody
// @Failure  404  {object}  common.ErrorBody
// @Failure  409  {object}  common.ErrorBody
// @Router   /admin/refunds/{id}/approve [post]
func (h *Handler) ApproveRefund(c *gin.Context) {
	id, ok := bindRefundID(c)
	if !ok {
		return
	}

	rf, err := h.service.ApproveRefund(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, refunddto.NewRefundResponse(rf))
}

// RejectRefund godoc
// @Summary  Admin: reject REQUESTED refund
// @Tags     admin-refunds
// @Produce  json
// @Security BearerAuth
// @Param    id  path  string  true  "Refund ID"
// @Success  200  {object}  refunddto.RefundResponse
// @Failure  401  {object}  common.ErrorBody
// @Failure  403  {object}  common.ErrorBody
// @Failure  404  {object}  common.ErrorBody
// @Failure  409  {object}  common.ErrorBody
// @Router   /admin/refunds/{id}/reject [post]
func (h *Handler) RejectRefund(c *gin.Context) {
	id, ok := bindRefundID(c)
	if !ok {
		return
	}

	rf, err := h.service.RejectRefund(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, refunddto.NewRefundResponse(rf))
}

// ProcessRefund godoc
// @Summary  Admin: process APPROVED refund to SUCCESS or FAILED
// @Tags     admin-refunds
// @Accept   json
// @Produce  json
// @Security BearerAuth
// @Param    id    path  string                          true  "Refund ID"
// @Param    body  body  refunddto.RefundProcessRequest  true  "Status"
// @Success  200   {object}  refunddto.RefundResponse
// @Failure  401   {object}  common.ErrorBody
// @Failure  403   {object}  common.ErrorBody
// @Failure  404   {object}  common.ErrorBody
// @Failure  409   {object}  common.ErrorBody
// @Failure  422   {object}  common.ErrorBody
// @Router   /admin/refunds/{id}/status [post]
func (h *Handler) ProcessRefund(c *gin.Context) {
	id, ok := bindRefundID(c)
	if !ok {
		return
	}

	var input refunddto.RefundProcessRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	rf, err := h.service.ProcessRefund(c.Request.Context(), id, model.RefundStatus(input.Status))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, refunddto.NewRefundResponse(rf))
}

func bindRefundID(c *gin.Context) (uuid.UUID, bool) {
	var uri refunddto.RefundUri
	if err := c.ShouldBindUri(&uri); err != nil {
		response.Validation(c, &uri, err)
		return uuid.Nil, false
	}
	id, _ := uuid.Parse(uri.ID) // sudah divalidasi tag uuid
	return id, true
}
