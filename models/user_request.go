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

type UserRequest struct {
	RequestId        string `orm:"column(user_request_id)"`
	ApiRequestId     string `orm:"column(api_request_id)"`
	UserId           string `orm:"column(user_id)"`
	Request          string `orm:"size(1000)"`
	RequestType      string `orm:"size(100)"`
	RequestStatus    string `orm:"size(255)"`
	RequestAmount    float64
	RequestResponse  string    `orm:"size(1000)"`
	CallbackResponse string    `orm:"size(1000)"`
	RequestDate      time.Time `orm:"type(datetime)"`
	DateCreated      time.Time `orm:"type(datetime);column(date_created)"`
	DateModified     time.Time `orm:"type(datetime);column(date_modified)"`
}

func (t *UserRequest) TableName() string {
	return "user_requests"
}

func init() {
	orm.RegisterModel(new(UserRequest))
}

// AddRequest insert a new UserRequest into database and returns
// last inserted Id on success.
func AddUserRequest(ctx context.Context, m *UserRequest) (id int64, err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	if m.RequestId == "" {
		m.RequestId = generateUserRequestID()
	}
	o := orm.NewOrm()
	id, err = o.InsertWithCtx(ctx, m)
	return
}

func generateUserRequestID() string {
	now := time.Now()
	// Format: YYMMDD.shortuuid.HHMMSS (e.g. 260725.27839f2.130525)
	datePart := now.Format("060102")
	timePart := now.Format("150405")
	uid := strings.ReplaceAll(uuid.NewString(), "-", "")
	shortUID := uid[:7]

	return fmt.Sprintf("%s.%s.%s", datePart, shortUID, timePart)
}

// GetRequestById retrieves UserRequest by Id. Returns error if
// Id doesn't exist
func GetUserRequestById(ctx context.Context, id string) (v *UserRequest, err error) {
	o := orm.NewOrm()
	v = &UserRequest{RequestId: id}
	if err = o.QueryTable(new(UserRequest)).Filter("RequestId", id).RelatedSel().OneWithCtx(ctx, v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllRequest retrieves all UserRequest matches certain condition. Returns empty list if
// no records exist
func GetAllUserRequest(ctx context.Context, query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(UserRequest))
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

	var l []UserRequest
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

// UpdateRequest updates UserRequest by Id and returns error if
// the record to be updated doesn't exist
func UpdateUserRequestById(ctx context.Context, m *UserRequest) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := UserRequest{RequestId: m.RequestId}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.UpdateWithCtx(ctx, m)
	}
	return
}

// DeleteRequest deletes UserRequest by Id and returns error if
// the record to be deleted doesn't exist
func DeleteUserRequest(ctx context.Context, id string) (err error) {
	ctx, cancel := observability.WriteContext(ctx)
	defer cancel()

	o := orm.NewOrm()
	v := UserRequest{RequestId: id}
	// ascertain id exists in the database
	if err = o.ReadWithCtx(ctx, &v); err == nil {
		_, err = o.DeleteWithCtx(ctx, &UserRequest{RequestId: id})
	}
	return
}
