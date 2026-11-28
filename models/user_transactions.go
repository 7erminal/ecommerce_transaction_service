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

type UserTransactions struct {
	TransactionId                string       `orm:"size(255);unique"`
	ServiceId                    string       `orm:"size(255)"`
	ServiceName                  string       `orm:"size(255)"`
	Request                      *UserRequest `orm:"rel(fk)"`
	TransactionCustomerReference string       `orm:"column(transaction_customer_reference);null"`
	Amount                       float64
	TransactingCurrency          string `orm:"size(255)"`
	SourceChannel                string `orm:"size(255)"`
	Source                       string `orm:"size(255)"`
	Destination                  string `orm:"size(255)"`
	Package                      string `orm:"size(255)"`
	Charge                       float64
	Commission                   float64
	Reference                    string `orm:"size(255);null"`
	ExternalReferenceNumber      string `orm:"size(255)"`
	IsAsync                      bool
	Status                       *Status_codes `orm:"rel(fk)"`
	CorpId                       string        `orm:"column(corp_id);size(255)"`
	ExtraDetails1                string        `orm:"size(255); column(extra_details_1)"`
	ExtraDetails2                string        `orm:"size(255); column(extra_details_2)"`
	ExtraDetails3                string        `orm:"size(255); column(extra_details_3)"`
	ClientResponseCode           string        `orm:"size(255); column(client_response_code)"`
	DateCreated                  time.Time     `orm:"type(datetime)"`
	DateModified                 time.Time     `orm:"type(datetime)"`
	CreatedBy                    string        `orm:"column(created_by)"`
	ModifiedBy                   string        `orm:"column(modified_by)"`
	Active                       int
}

func (t *UserTransactions) TableName() string {
	return "user_transactions"
}

func init() {
	orm.RegisterModel(new(UserTransactions))
}

// AddUserTransactions insert a new UserTransactions into database and returns
// last inserted Id on success.
func AddUserTransactions(ctx context.Context, m *UserTransactions) (id int64, err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	id, err = o.InsertWithCtx(ctx, m)
	observability.Mutation(ctx, "AddUserTransactions", "transaction_id", m.TransactionId, err)
	return
}

// GetUserTransactionsById retrieves UserTransactions by Id. Returns error if
// Id doesn't exist
func GetUserTransactionsById(ctx context.Context, id string) (v *UserTransactions, err error) {
	o := orm.NewOrm()
	v = &UserTransactions{TransactionId: id}
	if err = o.QueryTable(new(UserTransactions)).Filter("TransactionId", id).RelatedSel().OneWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllUserTransactions retrieves all UserTransactions matches certain condition. Returns empty list if
// no records exist
func GetAllUserTransactions(ctx context.Context, query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(UserTransactions))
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

	var l []UserTransactions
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

// UpdateUserTransactionsById updates UserTransactions by Id and returns error if
// the record to be updated doesn't exist
func UpdateUserTransactionsById(ctx context.Context, m *UserTransactions) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := UserTransactions{TransactionId: m.TransactionId}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.UpdateWithCtx(ctx, m)
	}
	observability.Mutation(ctx, "UpdateUserTransactionsById", "transaction_id", m.TransactionId, err)
	return
}

// UpdateUserTransactionStatusAndResponse updates only callback-related fields.
// This avoids full-struct updates that may panic when unrelated relation pointers are nil.
func UpdateUserTransactionStatusAndResponse(ctx context.Context, transactionId string, status *Status_codes, externalReferenceNumber string, clientResponseCode string, charge float64) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	if status == nil {
		return errors.New("status cannot be nil")
	}

	db, err := orm.GetDB("default")
	if err != nil {
		return err
	}
	res, err := db.ExecContext(ctx, "UPDATE user_transactions SET status_id = ?, charge = ?, external_reference_number = ?, client_response_code = ?, date_modified = ? WHERE transaction_id = ?",
		status.StatusId,
		charge,
		externalReferenceNumber,
		clientResponseCode,
		time.Now(),
		transactionId,
	)
	if err != nil {
		return err
	}

	if rows, rowsErr := res.RowsAffected(); rowsErr == nil && rows == 0 {
		return orm.ErrNoRows
	}

	return nil
}

// DeleteUserTransactions deletes UserTransactions by Id and returns error if
// the record to be deleted doesn't exist
func DeleteUserTransactions(ctx context.Context, id string) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := UserTransactions{TransactionId: id}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.DeleteWithCtx(ctx, &UserTransactions{TransactionId: id})
	}
	observability.Mutation(ctx, "DeleteUserTransactions", "transaction_id", id, err)
	return
}
