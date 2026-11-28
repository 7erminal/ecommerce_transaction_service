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

type Orders struct {
	OrderId       int64  `orm:"auto"`
	CustomerId    string `orm:"size(200);null"`
	CustomerName  string `orm:"size(255);null"`
	CustomerEmail string `orm:"size(255);null"`
	CustomerPhone string `orm:"size(255);null"`
	OrderNumber   string `orm:"size(100)"`
	Quantity      int
	Cost          float32
	OrderDesc     string         `orm:"size(500);column(order_desc)"`
	OrderLocation string         `orm:"size(255);column(order_location)"`
	Currency      string         `orm:"size(100);column(currency)"`
	OrderDate     time.Time      `orm:"type(datetime)"`
	OrderEndDate  time.Time      `orm:"type(datetime);null"`
	ReturnedDate  time.Time      `orm:"type(datetime);null"`
	DateCreated   time.Time      `orm:"type(datetime)"`
	DateModified  time.Time      `orm:"type(datetime)"`
	CreatedBy     string         `orm:"column(created_by)"`
	ModifiedBy    string         `orm:"column(modified_by)"`
	OrderDetails  []*Order_items `orm:"reverse(many);null;"`
}

func init() {
	orm.RegisterModel(new(Orders))
}

// AddOrders insert a new Orders into database and returns
// last inserted Id on success.
func AddOrders(ctx context.Context, m *Orders) (id int64, err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	id, err = o.InsertWithCtx(ctx, m)
	observability.Mutation(ctx, "AddOrders", "order_id", m.OrderId, err)
	return
}

// GetOrdersById retrieves Orders by Id. Returns error if
// Id doesn't exist
func GetOrdersById(ctx context.Context, id int64) (v *Orders, err error) {
	o := orm.NewOrm()
	v = &Orders{OrderId: id}
	if err = o.QueryTable(new(Orders)).Filter("OrderId", id).RelatedSel().OneWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetOrdersById retrieves Orders by Id. Returns error if
// Id doesn't exist
func GetOrdersByUser(ctx context.Context, id int64) (v *[]Orders, err error) {
	o := orm.NewOrm()
	v = &[]Orders{}
	if _, err = o.QueryTable(new(Orders)).Filter("CreatedBy__UserId", id).RelatedSel().AllWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetOrderCount retrieves Items by Id. Returns error if
// Id doesn't exist
func GetOrderCount(ctx context.Context, query map[string]string) (c int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Orders))
	for k, v := range query {
		// rewrite dot-notation to Object__Attribute
		k = strings.Replace(k, ".", "__", -1)
		qs = qs.Filter(k, v)
	}

	if c, err = qs.CountWithCtx(ctx); err == nil {
		return c, nil
	}
	return 0, err
}

// GetOrderCount retrieves Items by Id. Returns error if
// Id doesn't exist
func GetOrderCountByType(ctx context.Context) (c int64, err error) {
	o := orm.NewOrm()
	if c, err = o.QueryTable(new(Orders)).CountWithCtx(ctx); err == nil {
		return c, nil
	}
	return 0, err
}

// GetAllOrders retrieves all Orders matches certain condition. Returns empty list if
// no records exist
func GetAllOrders(ctx context.Context, query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Orders))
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

	var l []Orders
	qs = qs.OrderBy(sortFields...).RelatedSel()
	if _, err = qs.Limit(limit, offset).AllWithCtx(ctx, &l, fields...); err == nil {
		if len(fields) == 0 {
			for i := range l {
				orderItems := []Order_items{}
				if _, relErr := o.QueryTable(new(Order_items)).Filter("Order", l[i]).RelatedSel().AllWithCtx(ctx, &orderItems); relErr != nil {
					return nil, relErr
				}
				l[i].OrderDetails = make([]*Order_items, 0, len(orderItems))
				for j := range orderItems {
					l[i].OrderDetails = append(l[i].OrderDetails, &orderItems[j])
				}
			}
		}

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

// UpdateOrders updates Orders by Id and returns error if
// the record to be updated doesn't exist
func UpdateOrdersById(ctx context.Context, m *Orders) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := Orders{OrderId: m.OrderId}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.UpdateWithCtx(ctx, m)
	}
	observability.Mutation(ctx, "UpdateOrdersById", "order_id", m.OrderId, err)
	return
}

// DeleteOrders deletes Orders by Id and returns error if
// the record to be deleted doesn't exist
func DeleteOrders(ctx context.Context, id int64) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := Orders{OrderId: id}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.DeleteWithCtx(ctx, &Orders{OrderId: id})
	}
	observability.Mutation(ctx, "DeleteOrders", "order_id", id, err)
	return
}
