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

type UserInsTransactions struct {
	UserInsTransactionId   string `orm:"size(255);unique;column(ins_transaction_id)"`
	UserTransactionId      string `orm:"size(255);column(user_transaction_id)"`
	Amount                 float64
	Data                   string        `orm:"size(255);null"`
	SenderAccountNumber    string        `orm:"size(255)"`
	RecipientAccountNumber string        `orm:"size(255)"`
	ServiceId              string        `orm:"size(255)"`
	ServiceName            string        `orm:"size(255)"`
	Status                 *Status_codes `orm:"rel(fk);column(status)"`
	Request                string        `orm:"size(255);null"`
	Response               string        `orm:"size(255);null"`
	DateCreated            time.Time     `orm:"type(datetime)"`
	DateModified           time.Time     `orm:"type(datetime)"`
	CreatedBy              int
	ModifiedBy             int
	Active                 int
}

func init() {
	orm.RegisterModel(new(UserInsTransactions))
}

// AddUserInsTransactions insert a new UserInsTransactions into database and returns
// last inserted Id on success.
func AddUserInsTransactions(ctx context.Context, m *UserInsTransactions) (id int64, err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	id, err = o.InsertWithCtx(ctx, m)
	observability.Mutation(ctx, "AddUserInsTransactions", "transaction_id", m.UserInsTransactionId, err)
	return
}

// GetUserInsTransactionsById retrieves UserInsTransactions by Id. Returns error if
// Id doesn't exist
func GetUserInsTransactionsById(ctx context.Context, id string) (v *UserInsTransactions, err error) {
	o := orm.NewOrm()
	v = &UserInsTransactions{UserInsTransactionId: id}
	if err = o.QueryTable(new(UserInsTransactions)).Filter("UserInsTransactionId", id).RelatedSel().OneWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllUserInsTransactions retrieves all UserInsTransactions matches certain condition. Returns empty list if
// no records exist
func GetAllUserInsTransactions(ctx context.Context, query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(UserInsTransactions))
	// query k=v
	for k, v := range query {
		// rewrite dot-notation to Object__Attribute
		if strings.HasSuffix(k, "__in") {
			// split by comma into slice
			items := strings.Split(v, ",")

			// trim spaces
			for i := range items {
				items[i] = strings.TrimSpace(items[i])
			}

			k = strings.Replace(k, ".", "__", -1)
			qs = qs.Filter(k, items) // []string passed here ✅
		} else {
			k = strings.Replace(k, ".", "__", -1)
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

	var l []UserInsTransactions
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

// UpdateUserInsTransactions updates UserInsTransactions by Id and returns error if
// the record to be updated doesn't exist
func UpdateUserInsTransactionsById(ctx context.Context, m *UserInsTransactions) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := UserInsTransactions{UserInsTransactionId: m.UserInsTransactionId}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.UpdateWithCtx(ctx, m)
	}
	observability.Mutation(ctx, "UpdateUserInsTransactionsById", "transaction_id", m.UserInsTransactionId, err)
	return
}

// UpdateUserInsTransactionStatusAndResponse updates only callback-related fields.
// This avoids full-struct updates that may panic when unrelated relation pointers are nil.
func UpdateUserInsTransactionStatusAndResponse(ctx context.Context, userInsTransactionId string, status *Status_codes, response string) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	if status == nil {
		return errors.New("status cannot be nil")
	}

	db, err := orm.GetDB("default")
	if err != nil {
		return err
	}
	res, err := db.ExecContext(ctx, "UPDATE user_ins_transactions SET status = ?, response = ?, date_modified = ? WHERE ins_transaction_id = ?",
		status.StatusId,
		response,
		time.Now(),
		userInsTransactionId,
	)
	if err != nil {
		return err
	}

	if rows, rowsErr := res.RowsAffected(); rowsErr == nil && rows == 0 {
		return orm.ErrNoRows
	}

	return nil
}

// DeleteUserInsTransactions deletes UserInsTransactions by Id and returns error if
// the record to be deleted doesn't exist
func DeleteUserInsTransactions(ctx context.Context, id string) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := UserInsTransactions{UserInsTransactionId: id}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.DeleteWithCtx(ctx, &UserInsTransactions{UserInsTransactionId: id})
	}
	observability.Mutation(ctx, "DeleteUserInsTransactions", "transaction_id", id, err)
	return
}
