package payment

import (
	paymentdto "dbobackend/internal/dto/payment"
	"dbobackend/internal/model"
	"dbobackend/internal/service/payment"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/helloirfanaditya/go-response"
)

type Handler struct {
	service payment.PaymentService
}

func NewHandler(service payment.PaymentService) *Handler {
	return &Handler{service}
}

// GetInvoice godoc
// @Summary  Public: invoice detail by payment token
// @Tags     payment
// @Produce  json
// @Param    token  path  string  true  "Payment token"
// @Success  200    {object}  paymentdto.PaymentInvoiceResponse
// @Failure  404    {object}  common.ErrorBody
// @Failure  422    {object}  common.ErrorBody
// @Router   /pay/{token} [get]
func (h *Handler) GetInvoice(c *gin.Context) {
	var uri paymentdto.PaymentTokenUri
	if err := c.ShouldBindUri(&uri); err != nil {
		response.Validation(c, &uri, err)
		return
	}

	inv, err := h.service.GetInvoiceByToken(c.Request.Context(), uri.Token)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, paymentdto.NewPaymentInvoiceResponse(inv))
}

// CreateIntent godoc
// @Summary  Public: create PENDING payment intent
// @Tags     payment
// @Accept   json
// @Produce  json
// @Param    token  path      string                                 true  "Payment token"
// @Param    body   body      paymentdto.PaymentCreateIntentRequest  true  "Payment method"
// @Success  201    {object}  paymentdto.PaymentIntentResponse
// @Failure  404    {object}  common.ErrorBody
// @Failure  409    {object}  common.ErrorBody
// @Failure  422    {object}  common.ErrorBody
// @Router   /pay/{token}/intents [post]
func (h *Handler) CreateIntent(c *gin.Context) {
	var uri paymentdto.PaymentTokenUri
	if err := c.ShouldBindUri(&uri); err != nil {
		response.Validation(c, &uri, err)
		return
	}

	var input paymentdto.PaymentCreateIntentRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	intent, err := h.service.CreateIntent(
		c.Request.Context(),
		uri.Token,
		model.PaymentMethod(input.PaymentMethod),
	)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, paymentdto.NewPaymentIntentResponse(intent))
}

// SetIntentStatus godoc
// @Summary  Admin: resolve PENDING payment intent
// @Tags     admin-payment
// @Accept   json
// @Produce  json
// @Security BearerAuth
// @Param    id    path      string                             true  "Payment intent ID"
// @Param    body  body      paymentdto.PaymentSetStatusRequest true  "Status"
// @Success  200   {object}  paymentdto.PaymentIntentResponse
// @Failure  401   {object}  common.ErrorBody
// @Failure  403   {object}  common.ErrorBody
// @Failure  404   {object}  common.ErrorBody
// @Failure  409   {object}  common.ErrorBody
// @Failure  422   {object}  common.ErrorBody
// @Router   /admin/payment-intents/{id}/status [post]
func (h *Handler) SetIntentStatus(c *gin.Context) {
	var uri paymentdto.PaymentIntentUri
	if err := c.ShouldBindUri(&uri); err != nil {
		response.Validation(c, &uri, err)
		return
	}

	var input paymentdto.PaymentSetStatusRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	intentID, _ := uuid.Parse(uri.ID)

	intent, err := h.service.SetIntentStatus(
		c.Request.Context(),
		intentID,
		model.PaymentIntentStatus(input.Status),
	)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, paymentdto.NewPaymentIntentResponse(intent))
}
