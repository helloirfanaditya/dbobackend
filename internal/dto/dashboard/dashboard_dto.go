package dashboard

type DashboardQuery struct {
	MerchantID string `form:"merchantId" binding:"omitempty,uuid"`
	From       string `form:"from" binding:"omitempty,datetime=2006-01-02"`
	To         string `form:"to" binding:"omitempty,datetime=2006-01-02"`
}

type DashboardPaymentStatusResponse struct {
	Count int64   `json:"count"`
	Total float64 `json:"total"`
}

type DashboardResponse struct {
	TotalInvoices      int64                                     `json:"totalInvoices"`
	InvoicesByStatus   map[string]int64                          `json:"invoicesByStatus"`
	PaymentsByStatus   map[string]DashboardPaymentStatusResponse `json:"paymentsByStatus"`
	TotalPaymentAmount float64                                   `json:"totalPaymentAmount"`
	TotalRefundAmount  float64                                   `json:"totalRefundAmount"`
}
