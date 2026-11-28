package controllers

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"transaction_service/controllers/functions"
	"transaction_service/internal/observability"
	"transaction_service/models"
	"transaction_service/structs/requests"
	"transaction_service/structs/responses"

	beego "github.com/beego/beego/v2/server/web"
)

// CallbackController operations for Callback
type CallbackController struct {
	beego.Controller
}

// URLMapping ...
func (c *CallbackController) URLMapping() {
	c.Mapping("Post", c.Post)
}

// Post ...
// @Title Create
// @Description create Callback request
// @Param	body		body 	requests.CallbackRequest	true		"body for Callback content"
// @Success 201 {object} responses.CallbackResponse
// @Failure 403 body is empty
// @router /process [post]
func (c *CallbackController) Post() {
	var v requests.CallbackRequest

	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err != nil {
		c.Data["json"] = map[string]string{"error": "Invalid request body"}
		c.Ctx.Output.SetStatus(400)
		serveLegacy(&c.Controller)
		return
	}

	responseCode := 506
	responseMessage := "Invalid request"
	transaction := responses.Bil_transactionCustom{}

	// Handle successful callback
	transactionRef := v.TransactionId
	observability.Logger(c.Ctx.Request.Context()).Info("callback_received", "provider_reference", observability.BusinessID(v.ExternalTransactionId), "transaction_id", observability.BusinessID(transactionRef), "outcome", "received")

	// id, err := strconv.ParseInt(transactionId, 10, 64)
	// if err != nil {
	// 	responseCode = false
	// 	responseMessage = "Invalid transaction ID"
	// 	resp := responses.CallbackResponse{
	// 		StatusCode:    responseCode,
	// 		StatusMessage: responseMessage,
	// 		Result:        nil,
	// 	}
	// 	c.Data["json"] = resp
	// 	c.Ctx.Output.SetStatus(400)
	// 	c.ServeJSON()
	// 	return
	// }
	if resp, err := models.GetBil_transactionsByTransactionRefNum(c.Ctx.Request.Context(), transactionRef); err == nil {
		if resp != nil {
			// Update the transaction status
			statusCode := v.Status

			status, err := models.GetStatus_codesByCode(c.Ctx.Request.Context(), statusCode)
			if err == nil {
				resp.Status = status
				resp.DateModified = time.Now()
				resp.ExternalReferenceNumber = v.ExternalTransactionId
				resp.Commission, _ = strconv.ParseFloat(v.Commission, 64)
				resp.ClientResponseCode = v.ClientResponseCode
				// Update charge if needed
				if v.Charges > 0 {
					resp.Charge = v.Charges
				}
				resp.DateModified = time.Now()
				resp.Charge = v.Charges
			} else {
				c.Data["json"] = map[string]string{"error": "Status code not found"}
				c.Ctx.Output.SetStatus(404)
			}

			if err := models.UpdateBil_transactionsById(c.Ctx.Request.Context(), resp); err != nil {
				responseCode = 505
				responseMessage = "Failed to update transaction status"
				resp := responses.CallbackResponse{
					StatusCode:    responseCode,
					StatusMessage: responseMessage,
					Result:        nil,
				}
				c.Data["json"] = resp
				c.Ctx.Output.SetStatus(200)
			} else {
				// c.Data["json"] = map[string]string{"message": "Transaction updated successfully"}

				// Update payment history
				var fields []string
				var sortby []string
				var order []string
				var query = make(map[string]string)
				var limit int64 = 10
				var offset int64

				querySearch := "BilTransactionId__TransactionId:" + strconv.FormatInt(resp.TransactionId, 10)
				// query: k:v,k:v
				if v := querySearch; v != "" {
					for _, cond := range strings.Split(v, ",") {
						kv := strings.SplitN(cond, ":", 2)
						if len(kv) != 2 {
							c.Data["json"] = errors.New("Error: invalid query key/value pair")
							serveLegacy(&c.Controller)
							return
						}
						k, v := kv[0], kv[1]
						query[k] = v
					}
				}

				var insResponses []*responses.Bil_ins_transactionCustom

				insTxns, err := models.GetAllBil_ins_transactions(c.Ctx.Request.Context(), query, fields, sortby, order, offset, limit)
				if err == nil {
					for _, v := range insTxns {
						insTxnObj := v.(models.Bil_ins_transactions)

						insTxnObj.Status = status
						insTxnObj.DateModified = time.Now()

						if err := models.UpdateBil_ins_transactionsById(c.Ctx.Request.Context(), &insTxnObj); err != nil {
							observability.Logger(c.Ctx.Request.Context()).Error("Post_failed")
						} else {
						}

						bilTxnResp := responses.Bil_ins_transactionCustom{
							BilInsTransactionId:    insTxnObj.BilInsTransactionId,
							Amount:                 strconv.FormatFloat(insTxnObj.Amount, 'f', 2, 64),
							Biller:                 insTxnObj.BillerName,
							SenderAccountNumber:    insTxnObj.SenderAccountNumber,
							RecipientAccountNumber: insTxnObj.RecipientAccountNumber,
							Network:                insTxnObj.Network,
							Request:                insTxnObj.Request,
							Response:               insTxnObj.Response,
							Active:                 insTxnObj.Active,
						}
						insResponses = append(insResponses, &bilTxnResp)
					}
				} else {
					observability.Logger(c.Ctx.Request.Context()).Error("Post_failed")
				}

				// Update request with callback data
				resText, err := json.Marshal(v)
				if err != nil {
					observability.Logger(c.Ctx.Request.Context()).Error("Post_failed")

					// c.Data["json"] = "Invalid request format"
					// c.ServeJSON()
					// return
				}

				if biller, err := functions.GetBiller(&c.Controller, requests.GetBillerRequest{BillerId: resp.BillerCode}); err == nil {
					billerIdStr := strconv.FormatInt(biller.Biller.BillerId, 10)
					insTransaction := models.Bil_ins_transactions{
						BilTransactionId:       resp,
						Amount:                 v.Amount,
						BillerName:             biller.Biller.BillerName,
						BillerId:               billerIdStr,
						BillerCode:             biller.Biller.BillerCode,
						SenderAccountNumber:    resp.Source,
						RecipientAccountNumber: resp.Destination,
						Network:                resp.BillerCode,
						Status:                 status,
						Request:                string(resText),
						Response:               string(resText),
						DateCreated:            time.Now(),
						DateModified:           time.Now(),
						CreatedBy:              1,
						ModifiedBy:             1,
						Active:                 1,
					}

					if _, err := models.AddBil_ins_transactions(c.Ctx.Request.Context(), &insTransaction); err != nil {
						observability.Logger(c.Ctx.Request.Context()).Error("Post_failed")
					}
				}

				if request, err := models.GetRequestById(c.Ctx.Request.Context(), resp.Request.RequestId); err == nil {
					request.CallbackResponse = string(resText)

					request.DateModified = time.Now()
					if err := models.UpdateRequestById(c.Ctx.Request.Context(), request); err != nil {
						observability.Logger(c.Ctx.Request.Context()).Error("Post_failed")

						// c.Data["json"] = "Failed to update request"
						// c.ServeJSON()
						// return
					} else {
					}
				} else {
					observability.Logger(c.Ctx.Request.Context()).Error("Post_failed")
				}

				responseCode = 200
				responseMessage = "Transaction updated successfully"

				transaction = responses.Bil_transactionCustom{
					TransactionId:           strconv.FormatInt(resp.TransactionId, 10),
					TransactionRefNumber:    resp.TransactionRefNumber,
					Service:                 resp.ServiceName,
					BillerCode:              resp.BillerCode,
					Amount:                  strconv.FormatFloat(resp.Amount, 'f', 2, 64),
					TransactingCurrency:     resp.TransactingCurrency,
					SourceChannel:           resp.SourceChannel,
					Source:                  resp.Source,
					Destination:             resp.Destination,
					Charge:                  strconv.FormatFloat(resp.Charge, 'f', 2, 64),
					Commission:              strconv.FormatFloat(resp.Commission, 'f', 2, 64),
					ExternalReferenceNumber: resp.ExternalReferenceNumber,
					Status:                  resp.Status.StatusDescription,
					ExtraDetails1:           resp.ExtraDetails1,
					ExtraDetails2:           resp.ExtraDetails2,
					ExtraDetails3:           resp.ExtraDetails3,
					DateProcessed:           resp.DateModified,
					Active:                  resp.Active,
					InsTxns:                 insResponses,
				}

				c.Ctx.Output.SetStatus(200)
			}
		} else {
			responseCode = 507
			responseMessage = "Transaction not found"
			// c.Data["json"] = map[string]string{"error": "Transaction not found"}
			c.Ctx.Output.SetStatus(200)
		}
	} else {
		c.Data["json"] = map[string]string{"error": "Failed to retrieve transaction"}

		responseCode = 508
		responseMessage = "Failed to retrieve transaction"
		// c.Data["json"] = map[string]string{"error": "Transaction not found"}
		c.Ctx.Output.SetStatus(200)
	}

	resp := responses.CallbackResponse{
		StatusCode:    responseCode,
		StatusMessage: responseMessage,
		Result:        &transaction,
	}
	c.Data["json"] = resp
	serveLegacy(&c.Controller)
}

// UserTransactionCallback ...
// @Title UserTransactionCallback
// @Description create Callback request
// @Param	body		body 	requests.CallbackRequest	true		"body for Callback content"
// @Success 201 {object} responses.CallbackResponse
// @Failure 403 body is empty
// @router /tx/process [post]
func (c *CallbackController) UserTransactionCallback() {
	var v requests.CallbackRequest

	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err != nil {
		c.Data["json"] = map[string]string{"error": "Invalid request body"}
		c.Ctx.Output.SetStatus(400)
		serveLegacy(&c.Controller)
		return
	}

	responseCode := 506
	responseMessage := "Invalid request"
	transaction := responses.UserTransactions{}

	// Handle successful callback
	transactionRef := v.TransactionId
	observability.Logger(c.Ctx.Request.Context()).Info("callback_received", "provider_reference", observability.BusinessID(v.ExternalTransactionId), "transaction_id", observability.BusinessID(transactionRef), "outcome", "received")

	// id, err := strconv.ParseInt(transactionId, 10, 64)
	// if err != nil {
	// 	responseCode = false
	// 	responseMessage = "Invalid transaction ID"
	// 	resp := responses.CallbackResponse{
	// 		StatusCode:    responseCode,
	// 		StatusMessage: responseMessage,
	// 		Result:        nil,
	// 	}
	// 	c.Data["json"] = resp
	// 	c.Ctx.Output.SetStatus(400)
	// 	c.ServeJSON()
	// 	return
	// }
	if resp, err := models.GetUserTransactionsById(c.Ctx.Request.Context(), transactionRef); err == nil {
		if resp != nil {
			// Update the transaction status
			statusCode := v.Status

			status, err := models.GetStatus_codesByCode(c.Ctx.Request.Context(), statusCode)
			if err == nil {
				resp.Status = status
				resp.DateModified = time.Now()
				resp.ExternalReferenceNumber = v.ExternalTransactionId
				resp.Commission, _ = strconv.ParseFloat(v.Commission, 64)
				resp.ClientResponseCode = v.ClientResponseCode
				// Update charge if needed
				if v.Charges > 0 {
					resp.Charge = v.Charges
				}
				resp.DateModified = time.Now()
				resp.Charge = v.Charges
			} else {
				c.Data["json"] = map[string]string{"error": "Status code not found"}
				c.Ctx.Output.SetStatus(404)
			}

			if err := models.UpdateUserTransactionsById(c.Ctx.Request.Context(), resp); err != nil {
				responseCode = 505
				responseMessage = "Failed to update transaction status"
				resp := responses.CallbackResponse{
					StatusCode:    responseCode,
					StatusMessage: responseMessage,
					Result:        nil,
				}
				c.Data["json"] = resp
				c.Ctx.Output.SetStatus(200)
			} else {
				// c.Data["json"] = map[string]string{"message": "Transaction updated successfully"}

				// Update payment history
				var fields []string
				var sortby []string
				var order []string
				var query = make(map[string]string)
				var limit int64 = 10
				var offset int64

				querySearch := "UserTransactionId:" + resp.TransactionId
				// query: k:v,k:v
				if v := querySearch; v != "" {
					for _, cond := range strings.Split(v, ",") {
						kv := strings.SplitN(cond, ":", 2)
						if len(kv) != 2 {
							c.Data["json"] = errors.New("Error: invalid query key/value pair")
							serveLegacy(&c.Controller)
							return
						}
						k, v := kv[0], kv[1]
						query[k] = v
					}
				}

				var insResponses []responses.UserInsTransactions

				insTxns, err := models.GetAllUserInsTransactions(c.Ctx.Request.Context(), query, fields, sortby, order, offset, limit)
				if err == nil {
					for _, v := range insTxns {
						insTxnObj := v.(models.UserInsTransactions)

						insTxnObj.Status = status
						insTxnObj.DateModified = time.Now()

						if err := models.UpdateUserInsTransactionsById(c.Ctx.Request.Context(), &insTxnObj); err != nil {
							observability.Logger(c.Ctx.Request.Context()).Error("UserTransactionCallback_failed")
						} else {
						}

						txnResp := responses.UserInsTransactions{
							UserInsTransactionId:   insTxnObj.UserInsTransactionId,
							UserTransactionId:      insTxnObj.UserTransactionId,
							Amount:                 insTxnObj.Amount,
							Data:                   insTxnObj.Data,
							SenderAccountNumber:    insTxnObj.SenderAccountNumber,
							RecipientAccountNumber: insTxnObj.RecipientAccountNumber,
							Service:                insTxnObj.ServiceName,
							Status:                 insTxnObj.Status.StatusDescription,
							Request:                insTxnObj.Request,
							Response:               insTxnObj.Response,
						}
						insResponses = append(insResponses, txnResp)
					}
				} else {
					observability.Logger(c.Ctx.Request.Context()).Error("UserTransactionCallback_failed")
				}

				// Update request with callback data
				resText, err := json.Marshal(v)
				if err != nil {
					observability.Logger(c.Ctx.Request.Context()).Error("UserTransactionCallback_failed")

					// c.Data["json"] = "Invalid request format"
					// c.ServeJSON()
					// return
				}

				if request, err := models.GetRequestById(c.Ctx.Request.Context(), resp.Request.RequestId); err == nil {
					request.CallbackResponse = string(resText)

					request.DateModified = time.Now()
					if err := models.UpdateRequestById(c.Ctx.Request.Context(), request); err != nil {
						observability.Logger(c.Ctx.Request.Context()).Error("UserTransactionCallback_failed")

						// c.Data["json"] = "Failed to update request"
						// c.ServeJSON()
						// return
					} else {
					}
				} else {
					observability.Logger(c.Ctx.Request.Context()).Error("UserTransactionCallback_failed")
				}

				responseCode = 200
				responseMessage = "Transaction updated successfully"

				transaction = responses.UserTransactions{
					TransactionId:                resp.TransactionId,
					Service:                      resp.ServiceName,
					TransactionCustomerReference: resp.TransactionCustomerReference,
					Amount:                       resp.Amount,
					TransactingCurrency:          resp.TransactingCurrency,
					SourceChannel:                resp.SourceChannel,
					Source:                       resp.Source,
					Destination:                  resp.Destination,
					Package:                      resp.Package,
					Charge:                       resp.Charge,
					Commission:                   resp.Commission,
					ExternalReferenceNumber:      resp.ExternalReferenceNumber,
					Status:                       resp.Status.StatusDescription,
					ExtraDetails1:                resp.ExtraDetails1,
					ExtraDetails2:                resp.ExtraDetails2,
					ExtraDetails3:                resp.ExtraDetails3,
					ClientResponseCode:           resp.ClientResponseCode,
					DateCreated:                  resp.DateCreated,
					DateModified:                 resp.DateModified,
					CreatedBy:                    resp.CreatedBy,
					ModifiedBy:                   resp.ModifiedBy,
					Active:                       resp.Active,
					TransactionDetails:           &insResponses,
				}

				c.Ctx.Output.SetStatus(200)
			}
		} else {
			responseCode = 507
			responseMessage = "Transaction not found"
			// c.Data["json"] = map[string]string{"error": "Transaction not found"}
			c.Ctx.Output.SetStatus(200)
		}
	} else {
		c.Data["json"] = map[string]string{"error": "Failed to retrieve transaction"}

		responseCode = 508
		responseMessage = "Failed to retrieve transaction"
		// c.Data["json"] = map[string]string{"error": "Transaction not found"}
		c.Ctx.Output.SetStatus(200)
	}

	resp := responses.UserTxnCallbackResponse{
		StatusCode:    responseCode,
		StatusMessage: responseMessage,
		Result:        &transaction,
	}
	c.Data["json"] = resp
	serveLegacy(&c.Controller)
}
