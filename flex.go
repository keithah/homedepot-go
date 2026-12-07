package homedepot

import (
	"bytes"
	"encoding/json"
)

// flexString accepts a JSON string or number. Pro (B2B) accounts return
// storeNumber/registerNumber/transactionId as numbers; consumer accounts
// return strings.
type flexString string

func (f *flexString) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if bytes.Equal(b, []byte("null")) {
		*f = ""
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = flexString(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*f = flexString(n.String())
	return nil
}

// UnmarshalJSON lets OrderSummary decode numeric store/register/transaction
// fields while keeping them as strings in the public API.
func (o *OrderSummary) UnmarshalJSON(b []byte) error {
	type alias OrderSummary
	aux := struct {
		*alias
		StoreNumber    flexString `json:"storeNumber"`
		RegisterNumber flexString `json:"registerNumber"`
		TransactionID  flexString `json:"transactionId"`
	}{alias: (*alias)(o)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	o.StoreNumber = string(aux.StoreNumber)
	o.RegisterNumber = string(aux.RegisterNumber)
	o.TransactionID = string(aux.TransactionID)
	return nil
}

// UnmarshalJSON accepts a numeric storeNumber (Pro accounts).
func (o *OrderDetail) UnmarshalJSON(b []byte) error {
	type alias OrderDetail
	aux := struct {
		*alias
		StoreNumber flexString `json:"storeNumber"`
	}{alias: (*alias)(o)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	o.StoreNumber = string(aux.StoreNumber)
	return nil
}

// UnmarshalJSON accepts a numeric skuNumber (Pro accounts). It also fills
// UnitPrice and TotalPrice from netUnitPrice and pretaxTotal when the response
// omits them, as Pro in-store receipts do. An explicit zero is kept: a returned
// or cancelled line really has a zero total.
func (l *LineItem) UnmarshalJSON(b []byte) error {
	type alias LineItem
	aux := struct {
		*alias
		SkuNumber    flexString `json:"skuNumber"`
		UnitPrice    *float64   `json:"unitPrice"`
		TotalPrice   *float64   `json:"totalPrice"`
		NetUnitPrice float64    `json:"netUnitPrice"`
		PretaxTotal  float64    `json:"pretaxTotal"`
	}{alias: (*alias)(l)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	l.SKUNumber = string(aux.SkuNumber)
	l.UnitPrice = aux.NetUnitPrice
	if aux.UnitPrice != nil {
		l.UnitPrice = *aux.UnitPrice
	}
	l.TotalPrice = aux.PretaxTotal
	if aux.TotalPrice != nil {
		l.TotalPrice = *aux.TotalPrice
	}
	return nil
}

// IsInstore reports whether the summary is an in-store receipt. Consumer
// accounts set orderOrigin to "instore"; Pro (B2B) accounts set it to the
// store label (e.g. "#0100, Sample Store") and leave orderNumbers empty.
func (o OrderSummary) IsInstore() bool {
	if o.OrderOrigin == "instore" {
		return true
	}
	if o.OrderOrigin == "online" {
		return false
	}
	return len(o.OrderNumbers) == 0 && o.StoreNumber != "" && o.RegisterNumber != "" && o.TransactionID != ""
}
