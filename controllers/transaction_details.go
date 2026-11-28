package controllers

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"transaction_service/models"

	beego "github.com/beego/beego/v2/server/web"
)

// Transaction_detailsController operations for Transaction_details
type Transaction_detailsController struct {
	beego.Controller
}

// URLMapping ...
func (c *Transaction_detailsController) URLMapping() {
	// c.Mapping("Post", c.Post)
	c.Mapping("GetOne", c.GetOne)
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("Put", c.Put)
	c.Mapping("Delete", c.Delete)
}

// Post ...
// @Title Post
// @Description create Transaction_details
// @Param	body		body 	models.Transaction_details	true		"body for Transaction_details content"
// @Success 201 {int} models.Transaction_details
// @Failure 403 body is empty
// @router / [post]
// func (c *Transaction_detailsController) Post() {
// 	var v models.Transaction_details
// 	json.Unmarshal(c.Ctx.Input.RequestBody, &v)
// 	if _, err := models.AddTransaction_details(&v); err == nil {
// 		c.Ctx.Output.SetStatus(201)
// 		c.Data["json"] = v
// 	} else {
// 		c.Data["json"] = err.Error()
// 	}
// 	c.ServeJSON()
// }

// GetOne ...
// @Title Get One
// @Description get Transaction_details by id
// @Param	id		path 	string	true		"The key for staticblock"
// @Success 200 {object} models.Transaction_details
// @Failure 403 :id is empty
// @router /:id [get]
func (c *Transaction_detailsController) GetOne() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.ParseInt(idStr, 0, 64)
	v, err := models.GetTransaction_detailsById(c.Ctx.Request.Context(), id)
	if err != nil {
		c.Data["json"] = err.Error()
	} else {
		c.Data["json"] = v
	}
	serveLegacy(&c.Controller)
}

// GetAll ...
// @Title Get All
// @Description get Transaction_details
// @Param	query	query	string	false	"Filter. e.g. col1:v1,col2:v2 ..."
// @Param	fields	query	string	false	"Fields returned. e.g. col1,col2 ..."
// @Param	sortby	query	string	false	"Sorted-by fields. e.g. col1,col2 ..."
// @Param	order	query	string	false	"Order corresponding to each sortby field, if single value, apply to all sortby fields. e.g. desc,asc ..."
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} models.Transaction_details
// @Failure 403
// @router / [get]
func (c *Transaction_detailsController) GetAll() {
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

	l, err := models.GetAllTransaction_details(c.Ctx.Request.Context(), query, fields, sortby, order, offset, limit)
	if err != nil {
		c.Data["json"] = err.Error()
	} else {
		c.Data["json"] = l
	}
	serveLegacy(&c.Controller)
}

// Put ...
// @Title Put
// @Description update the Transaction_details
// @Param	id		path 	string	true		"The id you want to update"
// @Param	body		body 	models.Transaction_details	true		"body for Transaction_details content"
// @Success 200 {object} models.Transaction_details
// @Failure 403 :id is not int
// @router /:id [put]
func (c *Transaction_detailsController) Put() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.ParseInt(idStr, 0, 64)
	v := models.Transaction_details{TransactionDetailId: id}
	json.Unmarshal(c.Ctx.Input.RequestBody, &v)
	if err := models.UpdateTransaction_detailsById(c.Ctx.Request.Context(), &v); err == nil {
		c.Data["json"] = "OK"
	} else {
		c.Data["json"] = err.Error()
	}
	serveLegacy(&c.Controller)
}

// Delete ...
// @Title Delete
// @Description delete the Transaction_details
// @Param	id		path 	string	true		"The id you want to delete"
// @Success 200 {string} delete success!
// @Failure 403 id is empty
// @router /:id [delete]
func (c *Transaction_detailsController) Delete() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.ParseInt(idStr, 0, 64)
	if err := models.DeleteTransaction_details(c.Ctx.Request.Context(), id); err == nil {
		c.Data["json"] = "OK"
	} else {
		c.Data["json"] = err.Error()
	}
	serveLegacy(&c.Controller)
}
