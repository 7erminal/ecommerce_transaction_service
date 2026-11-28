package models

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"transaction_service/internal/observability"

	"github.com/beego/beego/v2/client/orm"
	"github.com/google/uuid"
)

type Transactions struct {
	TransactionId  string  `orm:"pk;size(36);column(request_id)"`
	Order          *Orders `orm:"rel(fk)"`
	BranchId       string  `orm:"size(255)"`
	BranchName     string  `orm:"size(255)"`
	Amount         float32
	CurrencyId     string    `orm:"size(255)"`
	CurrencySymbol string    `orm:"size(255)"`
	Status         *Status   `orm:"rel(fk);column(status_id)"`
	DateCreated    time.Time `orm:"type(datetime)"`
	DateModified   time.Time `orm:"type(datetime)"`
	CreatedBy      string    `orm:"size(255);column(created_by)"`
	ModifiedBy     string    `orm:"size(255);column(modified_by)"`
	Active         int
	ServiceId      string `orm:"size(255);column(service_id)"`
	ServiceName    string `orm:"size(255);column(service_name)"`
}

func init() {
	orm.RegisterModel(new(Transactions))
}

// AddTransactions insert a new Transactions into database and returns
// last inserted Id on success.
func AddTransactions(ctx context.Context, m *Transactions) (id int64, err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	if m.TransactionId == "" {
		m.TransactionId = generateTransactionID()
	}
	o := orm.NewOrm()
	id, err = o.InsertWithCtx(ctx, m)
	observability.Mutation(ctx, "AddTransactions", "transaction_id", m.TransactionId, err)
	return
}

func generateTransactionID() string {
	now := time.Now()
	// Format: YYMMDD.shortuuid.HHMMSS (e.g. 260725.27839f2.130525)
	datePart := now.Format("060102")
	timePart := now.Format("150405")
	uid := strings.ReplaceAll(uuid.NewString(), "-", "")
	shortUID := uid[:7]

	return fmt.Sprintf("%s.%s.%s", datePart, shortUID, timePart)
}

// GetTransactionsById retrieves Transactions by Id. Returns error if
// Id doesn't exist
func GetTransactionsById(ctx context.Context, id string) (v *Transactions, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Transactions))

	v = &Transactions{TransactionId: id}

	if err = qs.Filter("TransactionId", id).RelatedSel().OneWithCtx(ctx, v); err == nil {
		// q := Transactions{TransactionId: id}

		_, err = o.LoadRelatedWithCtx(ctx, v.Order, "OrderDetails")
		if err == nil {
		} else {
			observability.Logger(ctx).Error("GetTransactionsById_failed")
		}

		// v.Order = &v.Order

		// for _, orderD := range v.Order.OrderDetails {
		// }

		return v, nil
	}
	return nil, err
}

// GetOrdersById retrieves Orders by Id. Returns error if
// Id doesn't exist
func GetTransactionsByUser(ctx context.Context, id int64) (v *[]Transactions, err error) {
	o := orm.NewOrm()
	v = &[]Transactions{}
	if _, err = o.QueryTable(new(Transactions)).Filter("Order__CreatedBy__UserId", id).RelatedSel().AllWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetOrdersById retrieves Orders by Id. Returns error if
// Id doesn't exist
func GetTransactionsByUserWithDate(ctx context.Context, id int64, fromDate time.Time, toDate time.Time) (v *[]Transactions, err error) {
	o := orm.NewOrm()
	v = &[]Transactions{}
	if _, err = o.QueryTable(new(Transactions)).Filter("Order__CreatedBy__UserId", id).Filter("DateCreated__gte", fromDate).Filter("DateCreated__lte", toDate).RelatedSel().AllWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetOrdersById retrieves Orders by Id. Returns error if
// Id doesn't exist
func GetTransactionsByUserWithLimit(ctx context.Context, id int64, limit int) (v *[]Transactions, err error) {
	o := orm.NewOrm()
	v = &[]Transactions{}
	if _, err = o.QueryTable(new(Transactions)).Filter("Order__CreatedBy__UserId", id).RelatedSel().Limit(limit).AllWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllTransactions retrieves all Transactions matches certain condition. Returns empty list if
// no records exist
func GetAllTransactions(ctx context.Context, query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64, search map[string]string) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Transactions))

	if len(search) > 0 {
		cond := orm.NewCondition()
		for k, v := range search {
			// rewrite dot-notation to Object__Attribute
			k = strings.Replace(k, ".", "__", -1)
			if strings.Contains(k, "isnull") {
				qs = qs.Filter(k, (v == "true" || v == "1"))
			} else {
				cond = cond.Or(k+"__icontains", v)

				// qs = qs.Filter(k+"__icontains", v)
			}
		}

		qs = qs.SetCond(cond)
	}
	// query k=v
	for k, v := range query {
		// rewrite dot-notation to Object__Attribute
		k = strings.Replace(k, ".", "__", -1)

		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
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

	var l []Transactions
	qs = qs.OrderBy(sortFields...).RelatedSel()
	if _, err = qs.Limit(limit, offset).AllWithCtx(ctx, &l, fields...); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				// transaction := Transactions{TransactionId: v.TransactionId}

				// order.Customer = order.Customer
				_, err = o.LoadRelatedWithCtx(ctx, v.Order, "OrderDetails")
				if err == nil {
				} else {
					observability.Logger(ctx).Error("GetAllTransactions_failed")
				}

				ml = append(ml, v)
			}
		} else {
			// trim unused fields

			for _, v := range l {
				m := make(map[string]interface{})
				transaction := Transactions{TransactionId: v.TransactionId}
				err := o.ReadWithCtx(ctx, &transaction)
				if err == nil {
					_, err := o.LoadRelatedWithCtx(ctx, &transaction, "Order__OrderDetails")
					if err == nil {
					}
				} else {
					observability.Logger(ctx).Error("GetAllTransactions_failed")
				}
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

// UpdateTransactions updates Transactions by Id and returns error if
// the record to be updated doesn't exist
func UpdateTransactionsById(ctx context.Context, m *Transactions) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := Transactions{TransactionId: m.TransactionId}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.UpdateWithCtx(ctx, m)
	}
	observability.Mutation(ctx, "UpdateTransactionsById", "transaction_id", m.TransactionId, err)
	return
}

// DeleteTransactions deletes Transactions by Id and returns error if
// the record to be deleted doesn't exist
func DeleteTransactions(ctx context.Context, id string) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := Transactions{TransactionId: id}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.DeleteWithCtx(ctx, &Transactions{TransactionId: id})
	}
	observability.Mutation(ctx, "DeleteTransactions", "transaction_id", id, err)
	return
}

// GetTransactionCount retrieves Items by Id. Returns error if
// Id doesn't exist
func GetTransactionCount(ctx context.Context, query map[string]string, search map[string]string) (c int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Transactions))
	if len(search) > 0 {
		cond := orm.NewCondition()
		for k, v := range search {
			// rewrite dot-notation to Object__Attribute
			k = strings.Replace(k, ".", "__", -1)
			if strings.Contains(k, "isnull") {
				qs = qs.Filter(k, (v == "true" || v == "1"))
			} else {
				cond = cond.Or(k+"__icontains", v)

				// qs = qs.Filter(k+"__icontains", v)
			}
		}

		qs = qs.SetCond(cond)
	}

	for k, v := range query {
		// rewrite dot-notation to Object__Attribute
		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}

	if c, err = qs.RelatedSel().CountWithCtx(ctx); err == nil {
		return c, nil
	}
	return 0, err
}
