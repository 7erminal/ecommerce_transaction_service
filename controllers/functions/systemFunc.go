package functions

import (
	"context"
	"encoding/json"
	"io"
	"strconv"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	"transaction_service/api"
	"transaction_service/internal/observability"
	"transaction_service/structs/responses"
)

func backgroundRunner() *observability.Runner {
	limit, err := strconv.Atoi(observability.Config("BACKGROUND_CONCURRENCY", "background_concurrency", "8"))
	if err != nil || limit < 1 {
		limit = 8
	}
	d, err := time.ParseDuration(observability.Config("BACKGROUND_TIMEOUT", "background_timeout", "15s"))
	if err != nil || d <= 0 {
		d = 15 * time.Second
	}
	return observability.NewRunner(limit, d)
}

var customerUpdates = backgroundRunner()

// ScheduleCustomerUpdate snapshots immutable values, never a Beego controller.
func ScheduleCustomerUpdate(ctx context.Context, customerID, date string) {
	customerUpdates.Go(ctx, func(ctx context.Context) { UpdateCustomer(ctx, customerID, date) })
}

func UpdateCustomer(ctx context.Context, customerid, transactionDate string) (resp responses.CustomerResponseDTO) {
	host, _ := beego.AppConfig.String("customerBaseUrl")
	request := api.NewRequest(host, "/v1/customers/last-txn/"+customerid, api.PUT)
	request.Params["TransactionDate"] = transactionDate
	client := api.Client{Request: request, Type_: "params"}
	res, err := client.SendRequest(ctx)
	if err != nil {
		observability.Logger(ctx).Error("customer_update_completed", "outcome", "failure")
		return
	}
	defer res.Body.Close()
	read, err := io.ReadAll(res.Body)
	if err != nil {
		observability.Logger(ctx).Error("customer_update_completed", "outcome", "failure")
		return
	}
	if json.Unmarshal(read, &resp) != nil {
		observability.Logger(ctx).Error("customer_update_completed", "outcome", "failure")
		return
	}
	observability.Logger(ctx).Info("customer_update_completed", "status", res.StatusCode, "outcome", "response")
	return
}

func CheckItemAfterOrder(ctx context.Context, itemId string) (data responses.CustomerResponseAltDTO) {
	host, _ := beego.AppConfig.String("itemsBaseUrl")
	data.StatusCode = 406
	data.StatusDesc = "Something went wrong"
	client := api.Client{Request: api.NewRequest(host, "/v1/items/check-item-quantity/"+itemId, api.GET), Type_: "params"}
	res, err := client.SendRequest(ctx)
	if err != nil {
		return
	}
	defer res.Body.Close()
	read, err := io.ReadAll(res.Body)
	if err != nil {
		return
	}
	_ = json.Unmarshal(read, &data)
	return
}
