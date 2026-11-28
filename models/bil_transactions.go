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

type Bil_transactions struct {
	TransactionId           int64    `orm:"auto"`
	TransactionRefNumber    string   `orm:"size(255);unique"`
	ServiceId               string   `orm:"size(255)"`
	ServiceName             string   `orm:"size(255)"`
	BillerCode              string   `orm:"size(255)"`
	Request                 *Request `orm:"rel(fk)"`
	TransactionBy           string   `orm:"size(255);column(transaction_by)"`
	Amount                  float64
	TransactingCurrency     string `orm:"size(255)"`
	SourceChannel           string `orm:"size(255)"`
	Source                  string `orm:"size(255)"`
	Destination             string `orm:"size(255)"`
	Package                 string `orm:"size(255)"`
	Charge                  float64
	Commission              float64
	ExternalReferenceNumber string `orm:"size(255)"`
	IsAsync                 bool
	CorpId                  string        `orm:"size(255)"`
	Status                  *Status_codes `orm:"rel(fk)"`
	ExtraDetails1           string        `orm:"size(255); column(extra_details_1)"`
	ExtraDetails2           string        `orm:"size(255); column(extra_details_2)"`
	ExtraDetails3           string        `orm:"size(255); column(extra_details_3)"`
	ClientResponseCode      string        `orm:"size(255); column(client_response_code)"`
	DateCreated             time.Time     `orm:"type(datetime)"`
	DateModified            time.Time     `orm:"type(datetime)"`
	CreatedBy               string        `orm:"size(255);column(created_by)"`
	ModifiedBy              string        `orm:"size(255);column(modified_by)"`
	Active                  int
}

func (t *Bil_transactions) TableName() string {
	return "bil_transactions"
}

func init() {
	orm.RegisterModel(new(Bil_transactions))
}

// AddBil_transactions insert a new Bil_transactions into database and returns
// last inserted Id on success.
func AddBil_transactions(ctx context.Context, m *Bil_transactions) (id int64, err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	id, err = o.InsertWithCtx(ctx, m)
	observability.Mutation(ctx, "AddBil_transactions", "transaction_id", m.TransactionId, err)
	return
}

// GetBil_transactionsById retrieves Bil_transactions by Id. Returns error if
// Id doesn't exist
func GetBil_transactionsById(ctx context.Context, id int64) (v *Bil_transactions, err error) {
	o := orm.NewOrm()
	v = &Bil_transactions{TransactionId: id}
	if err = o.QueryTable(new(Bil_transactions)).Filter("TransactionId", id).RelatedSel().OneWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

func GetBil_transactionsByTransactionRefNum(ctx context.Context, id string) (v *Bil_transactions, err error) {
	o := orm.NewOrm()
	v = &Bil_transactions{TransactionRefNumber: id}
	if err = o.QueryTable(new(Bil_transactions)).Filter("TransactionRefNumber", id).RelatedSel().OneWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllBil_transactions retrieves all Bil_transactions matches certain condition. Returns empty list if
// no records exist
func GetAllBil_transactions(ctx context.Context, query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Bil_transactions))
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

	var l []Bil_transactions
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

// UpdateBil_transactions updates Bil_transactions by Id and returns error if
// the record to be updated doesn't exist
func UpdateBil_transactionsById(ctx context.Context, m *Bil_transactions) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := Bil_transactions{TransactionId: m.TransactionId}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.UpdateWithCtx(ctx, m)
	}
	observability.Mutation(ctx, "UpdateBil_transactionsById", "transaction_id", m.TransactionId, err)
	return
}

// DeleteBil_transactions deletes Bil_transactions by Id and returns error if
// the record to be deleted doesn't exist
func DeleteBil_transactions(ctx context.Context, id int64) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := Bil_transactions{TransactionId: id}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.DeleteWithCtx(ctx, &Bil_transactions{TransactionId: id})
	}
	observability.Mutation(ctx, "DeleteBil_transactions", "transaction_id", id, err)
	return
}
