package dashboard

import (
	"time"

	dashboarddto "dbobackend/internal/dto/dashboard"
	dashboardsvc "dbobackend/internal/service/dashboard"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/helloirfanaditya/go-response"
)

type Handler struct {
	service dashboardsvc.DashboardService
}

func NewHandler(service dashboardsvc.DashboardService) *Handler {
	return &Handler{service: service}
}

// Dashboard godoc
// @Summary  Admin: dashboard statistics
// @Tags     admin-dashboard
// @Produce  json
// @Security BearerAuth
// @Param    merchantId  query  string  false  "Filter by merchant UUID"
// @Param    from        query  string  false  "YYYY-MM-DD, inclusive"
// @Param    to          query  string  false  "YYYY-MM-DD, inclusive"
// @Success  200         {object}  dashboarddto.DashboardResponse
// @Failure  401         {object}  common.ErrorBody
// @Failure  403         {object}  common.ErrorBody
// @Failure  422         {object}  common.ErrorBody
// @Router   /admin/dashboard [get]
func (h *Handler) Dashboard(c *gin.Context) {
	var query dashboarddto.DashboardQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Validation(c, &query, err)
		return
	}

	var in dashboardsvc.DashboardInput
	if query.MerchantID != "" {
		id, _ := uuid.Parse(query.MerchantID)
		in.MerchantID = &id
	}
	if query.From != "" {
		t, _ := time.Parse("2006-01-02", query.From)
		in.From = &t
	}
	if query.To != "" {
		t, _ := time.Parse("2006-01-02", query.To)
		in.To = &t
	}

	res, err := h.service.Dashboard(c.Request.Context(), in)
	if err != nil {
		response.Error(c, err)
		return
	}

	payments := make(map[string]dashboarddto.DashboardPaymentStatusResponse, len(res.PaymentsByStatus))
	for status, p := range res.PaymentsByStatus {
		payments[status] = dashboarddto.DashboardPaymentStatusResponse{Count: p.Count, Total: p.Total}
	}

	response.Success(c, dashboarddto.DashboardResponse{
		TotalInvoices:      res.TotalInvoices,
		InvoicesByStatus:   res.InvoicesByStatus,
		PaymentsByStatus:   payments,
		TotalPaymentAmount: res.TotalPaymentAmount,
		TotalRefundAmount:  res.TotalRefundAmount,
	})
}
