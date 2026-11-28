package models

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"time"

	"transaction_service/internal/observability"

	"github.com/beego/beego/v2/client/orm"
)

type Order_items struct {
	OrderItemId  int64   `orm:"auto"`
	Order        *Orders `orm:"rel(fk)"`
	Item         string  `orm:"column(item_id)"`
	ItemName     string  `orm:"size(255);column(item_name)"`
	Category     string  `orm:"size(255);column(item_category)"`
	UnitPrice    float32 `orm:"column(unit_price)"`
	Quantity     int
	Status       *Status   `orm:"rel(fk);column(item_status)"`
	TotalPrice   float32   `orm:"column(total_price)"`
	OrderDate    time.Time `orm:"type(datetime)"`
	DateCreated  time.Time `orm:"type(datetime)"`
	DateModified time.Time `orm:"type(datetime)"`
	CreatedBy    string    `orm:"size(255);column(created_by)"`
	ModifiedBy   string    `orm:"size(255);column(modified_by)"`
	Comment      string
}

func init() {
	orm.RegisterModel(new(Order_items))
}

// AddOrder_items insert a new Order_items into database and returns
// last inserted Id on success.
func AddOrder_items(ctx context.Context, m *Order_items) (id int64, err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	id, err = o.InsertWithCtx(ctx, m)
	observability.Mutation(ctx, "AddOrder_items", "order_item_id", m.OrderItemId, err)
	return
}

// GetOrder_itemsById retrieves Order_items by Id. Returns error if
// Id doesn't exist
func GetOrder_itemsById(ctx context.Context, id int64) (v *Order_items, err error) {
	o := orm.NewOrm()
	v = &Order_items{OrderItemId: id}
	if err = o.QueryTable(new(Order_items)).Filter("OrderItemId", id).RelatedSel().OneWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

func GetOrder_itemsByOrder(ctx context.Context, order Orders) (q *[]Order_items, err error) {
	o := orm.NewOrm()
	v := []Order_items{}
	if _, err := o.QueryTable(new(Order_items)).Filter("Order", order).RelatedSel().AllWithCtx(ctx, &v); err == nil {
		return &v, nil
	}
	return nil, err
}

// GetAllOrder_items retrieves all Order_items matches certain condition. Returns empty list if
// no records exist
func GetAllOrder_items(ctx context.Context, query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Order_items))
	// query k=v
	for k, v := range query {
		// rewrite dot-notation to Object__Attribute
		k = strings.Replace(k, ".", "__", -1)
		qs = qs.Filter(k, v)
	}
	// order by:
	var sortFields []string
	if len(sortby) != 0 {
		if len(sortby) == len(order) {
			// 1) for each sort field, there is an associated order
			for i, v := range sortby {
				orderby := ""
				if order[i] == "desc" {
					orderby = "-" + v
				} else if order[i] == "asc" {
					orderby = v
				} else {
					return nil, errors.New("Error: Invalid order. Must be either [asc|desc]")
				}
				sortFields = append(sortFields, orderby)
			}
			qs = qs.OrderBy(sortFields...)
		} else if len(sortby) != len(order) && len(order) == 1 {
			// 2) there is exactly one order, all the sorted fields will be sorted by this order
			for _, v := range sortby {
				orderby := ""
				if order[0] == "desc" {
					orderby = "-" + v
				} else if order[0] == "asc" {
					orderby = v
				} else {
					return nil, errors.New("Error: Invalid order. Must be either [asc|desc]")
				}
				sortFields = append(sortFields, orderby)
			}
		} else if len(sortby) != len(order) && len(order) != 1 {
			return nil, errors.New("Error: 'sortby', 'order' sizes mismatch or 'order' size is not 1")
		}
	} else {
		if len(order) != 0 {
			return nil, errors.New("Error: unused 'order' fields")
		}
	}

	var l []Order_items
	qs = qs.OrderBy(sortFields...).RelatedSel()
	if _, err = qs.Limit(limit, offset).AllWithCtx(ctx, &l, fields...); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			// trim unused fields
			for _, v := range l {
				m := make(map[string]interface{})
				val := reflect.ValueOf(v)
				for _, fname := range fields {
					m[fname] = val.FieldByName(fname).Interface()
				}
				ml = append(ml, m)
			}
		}
		return ml, nil
	}
	return nil, err
}

// UpdateOrder_items updates Order_items by Id and returns error if
// the record to be updated doesn't exist
func UpdateOrder_itemsById(ctx context.Context, m *Order_items) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := Order_items{OrderItemId: m.OrderItemId}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.UpdateWithCtx(ctx, m)
	}
	observability.Mutation(ctx, "UpdateOrder_itemsById", "order_item_id", m.OrderItemId, err)
	return
}

// DeleteOrder_items deletes Order_items by Id and returns error if
// the record to be deleted doesn't exist
func DeleteOrder_items(ctx context.Context, id int64) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := Order_items{OrderItemId: id}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.DeleteWithCtx(ctx, &Order_items{OrderItemId: id})
	}
	observability.Mutation(ctx, "DeleteOrder_items", "order_item_id", id, err)
	return
}
