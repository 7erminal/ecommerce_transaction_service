package controllers

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"transaction_service/controllers/functions"
	"transaction_service/internal/observability"
	"transaction_service/models"
	"transaction_service/structs/requests"
	"transaction_service/structs/responses"

	beego "github.com/beego/beego/v2/server/web"
)

// Order_itemsController operations for Order_items
type Order_itemsController struct {
	beego.Controller
}

// URLMapping ...
func (c *Order_itemsController) URLMapping() {
	c.Mapping("Post", c.Post)
	c.Mapping("GetOne", c.GetOne)
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("Put", c.Put)
	c.Mapping("Delete", c.Delete)
}

// Post ...
// @Title Post
// @Description create Order_items
// @Param	body		body 	models.Order_items	true		"body for Order_items content"
// @Success 201 {int} models.Order_items
// @Failure 403 body is empty
// @router / [post]
func (c *Order_itemsController) Post() {
	var v models.Order_items
	json.Unmarshal(c.Ctx.Input.RequestBody, &v)
	if _, err := models.AddOrder_items(c.Ctx.Request.Context(), &v); err == nil {
		c.Ctx.Output.SetStatus(201)
		c.Data["json"] = v
	} else {
		c.Data["json"] = err.Error()
	}
	serveLegacy(&c.Controller)
}

// GetOne ...
// @Title Get One
// @Description get Order_items by id
// @Param	id		path 	string	true		"The key for staticblock"
// @Success 200 {object} models.Order_items
// @Failure 403 :id is empty
// @router /:id [get]
func (c *Order_itemsController) GetOne() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.ParseInt(idStr, 0, 64)
	v, err := models.GetOrder_itemsById(c.Ctx.Request.Context(), id)
	if err != nil {
		c.Data["json"] = err.Error()
	} else {
		c.Data["json"] = v
	}
	serveLegacy(&c.Controller)
}

// GetAll ...
// @Title Get All
// @Description get Order_items
// @Param	query	query	string	false	"Filter. e.g. col1:v1,col2:v2 ..."
// @Param	fields	query	string	false	"Fields returned. e.g. col1,col2 ..."
// @Param	sortby	query	string	false	"Sorted-by fields. e.g. col1,col2 ..."
// @Param	order	query	string	false	"Order corresponding to each sortby field, if single value, apply to all sortby fields. e.g. desc,asc ..."
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} models.Order_items
// @Failure 403
// @router / [get]
func (c *Order_itemsController) GetAll() {
	var fields []string
	var sortby []string
	var order []string
	var query = make(map[string]string)
	var limit int64 = 10
	var offset int64

	// fields: col1,col2,entity.col3
	if v := c.GetString("fields"); v != "" {
		fields = strings.Split(v, ",")
	}
	// limit: 10 (default is 10)
	if v, err := c.GetInt64("limit"); err == nil {
		limit = v
	}
	// offset: 0 (default is 0)
	if v, err := c.GetInt64("offset"); err == nil {
		offset = v
	}
	// sortby: col1,col2
	if v := c.GetString("sortby"); v != "" {
		sortby = strings.Split(v, ",")
	}
	// order: desc,asc
	if v := c.GetString("order"); v != "" {
		order = strings.Split(v, ",")
	}
	// query: k:v,k:v
	if v := c.GetString("query"); v != "" {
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

	l, err := models.GetAllOrder_items(c.Ctx.Request.Context(), query, fields, sortby, order, offset, limit)
	if err != nil {
		c.Data["json"] = err.Error()
	} else {
		c.Data["json"] = l
	}
	serveLegacy(&c.Controller)
}

// Put ...
// @Title Put
// @Description update the Order_items
// @Param	id		path 	string	true		"The id you want to update"
// @Param	body		body 	models.Order_items	true		"body for Order_items content"
// @Success 200 {object} responses.OrderItemsCustom
// @Failure 403 :id is not int
// @router /:id [put]
func (c *Order_itemsController) Put() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.ParseInt(idStr, 0, 64)
	v := requests.UpdateOrderItemDTO{OrderItemId: idStr}
	json.Unmarshal(c.Ctx.Input.RequestBody, &v)
	if orderItem, err := models.GetOrder_itemsById(c.Ctx.Request.Context(), id); err != nil {
	} else {
		if status, err := models.GetStatusByName(c.Ctx.Request.Context(), v.Status); err == nil {
			orderItem.Status = status
			orderItem.Comment = v.Comment
			orderItem.ModifiedBy = v.ModifiedBy
			if err := models.UpdateOrder_itemsById(c.Ctx.Request.Context(), orderItem); err == nil {
				if _, err := functions.GetItem(&c.Controller, requests.GetItemRequest{ItemId: orderItem.Item}); err != nil {
					observability.Logger(c.Ctx.Request.Context()).Error("Put_failed")
				} else {
					// item.Item.Status = status
					// if err := functions.UpdateItem(&c.Controller, requests.UpdateItemRequest{ItemId: item.Item.ItemId, Status: status}); err != nil {
					// }
				}
				orderIdStr := strconv.FormatInt(orderItem.Order.OrderId, 10)
				// o := responses.OrdersCustom{
				// 	OrderId:      orderIdStr,
				// 	OrderNumber:  orderItem.Order.OrderNumber,
				// 	Quantity:     orderItem.Order.Quantity,
				// 	Cost:         orderItem.Order.Cost,
				// 	Currency:     orderItem.Order.Currency,
				// 	OrderDate:    orderItem.Order.OrderDate,
				// 	DateCreated:  orderItem.Order.DateCreated,
				// 	DateModified: orderItem.Order.DateModified,
				// }
				// orderIdStr := strconv.FormatInt(o.OrderId, 10)

				itemAlt := responses.ItemAlt{
					ItemId:       orderItem.Item,
					ItemName:     orderItem.ItemName,
					Category:     orderItem.Category,
					Price:        orderItem.UnitPrice,
					Currency:     orderItem.Order.Currency,
					DateCreated:  orderItem.DateCreated,
					DateModified: orderItem.DateModified,
				}
				oi := responses.OrderItemsCustom{
					OrderItemId: orderItem.OrderItemId,
					OrderId:     orderIdStr,
					Item:        &itemAlt,
					Quantity:    orderItem.Quantity,
					Status:      orderItem.Status.Status,
					OrderDate:   orderItem.OrderDate,
					Comment:     orderItem.Comment,
				}
				resp := responses.OrderItemResponseDTO{StatusCode: 200, StatusDesc: "Order item updated successfully", OrderItem: &oi}
				c.Data["json"] = resp
			} else {
				observability.Logger(c.Ctx.Request.Context()).Error("Put_failed")

				// c.Data["json"] = err.Error()

				resp := responses.OrderItemResponseDTO{StatusCode: 608, StatusDesc: "Order item update failed", OrderItem: nil}
				c.Data["json"] = resp
			}
		} else {
			observability.Logger(c.Ctx.Request.Context()).Error("Put_failed")

			resp := responses.OrderItemResponseDTO{StatusCode: 608, StatusDesc: "Order item update failed. Status not found", OrderItem: nil}
			c.Data["json"] = resp
		}
	}
	serveLegacy(&c.Controller)
}

// Delete ...
// @Title Delete
// @Description delete the Order_items
// @Param	id		path 	string	true		"The id you want to delete"
// @Success 200 {string} delete success!
// @Failure 403 id is empty
// @router /:id [delete]
func (c *Order_itemsController) Delete() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.ParseInt(idStr, 0, 64)
	if err := models.DeleteOrder_items(c.Ctx.Request.Context(), id); err == nil {
		c.Data["json"] = "OK"
	} else {
		c.Data["json"] = err.Error()
	}
	serveLegacy(&c.Controller)
}
