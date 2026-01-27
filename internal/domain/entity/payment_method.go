package entity

import (
	"strings"
)

type PaymentMethod int

const (
	PAYMENT_METHOD_UNSPECIFIED PaymentMethod = iota
	PAYMENT_METHOD_CASH
	PAYMENT_METHOD_WALLET
	PAYMENT_METHOD_CARD
)

var PaymentMethodMapping = map[string]PaymentMethod{
	"PAYMENT_METHOD_UNSPECIFIED": PAYMENT_METHOD_UNSPECIFIED,
	"PAYMENT_METHOD_CASH":        PAYMENT_METHOD_CASH,
	"PAYMENT_METHOD_WALLET":      PAYMENT_METHOD_WALLET,
	"PAYMENT_METHOD_CARD":        PAYMENT_METHOD_CARD,
}

func (p PaymentMethod) String() string {
	switch p {
	case PAYMENT_METHOD_UNSPECIFIED:
		return "PAYMENT_METHOD_UNSPECIFIED"
	case PAYMENT_METHOD_CASH:
		return "PAYMENT_METHOD_CASH"
	case PAYMENT_METHOD_WALLET:
		return "PAYMENT_METHOD_WALLET"
	case PAYMENT_METHOD_CARD:
		return "PAYMENT_METHOD_CARD"

	default:
		return ""
	}
}

func ConvertPaymentMethod(input string) PaymentMethod {
	s := strings.TrimSpace(strings.ToUpper(input))

	converted, ok := PaymentMethodMapping[s]
	if ok {
		return converted
	}

	return PAYMENT_METHOD_UNSPECIFIED
}
