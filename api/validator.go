package api

import (
	"reflect"

	"github.com/go-playground/validator/v10"
	"github.com/lukashevich-nikitka/lrn_udemy_go_be_bank/util"
)

var validCurrency validator.Func = func(fieldLevel validator.FieldLevel) bool {
	if currency, ok := reflect.TypeAssert[string](fieldLevel.Field()); ok {
		return util.IsSupportedCurrency(currency)
	}
	return false
}
