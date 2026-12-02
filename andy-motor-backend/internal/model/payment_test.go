package model

import "testing"

func TestCalcPaymentProgress(t *testing.T) {
	cases := []struct {
		name        string
		total, paid int64
		want        PaymentProgress
	}{
		{"belum bayar", 40000, 0, PaymentUnpaid},
		{"sebagian", 40000, 15000, PaymentPartial},
		{"tepat lunas", 40000, 40000, PaymentPaid},
		{"lebih dari total", 40000, 50000, PaymentPaid},
		{"negatif dianggap belum bayar", 40000, -1, PaymentUnpaid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CalcPaymentProgress(tc.total, tc.paid); got != tc.want {
				t.Fatalf("CalcPaymentProgress(%d, %d) = %q, harap %q", tc.total, tc.paid, got, tc.want)
			}
		})
	}
}

func TestPaymentEnumsValid(t *testing.T) {
	for _, m := range []PaymentMethod{PaymentMethodCash, PaymentMethodTransfer, PaymentMethodQRIS, PaymentMethodDebit} {
		if !m.Valid() {
			t.Errorf("metode %q seharusnya valid", m)
		}
	}
	if PaymentMethod("bitcoin").Valid() {
		t.Error("metode bitcoin seharusnya tidak valid")
	}
	if !PayableSale.Valid() || !PayableServiceOrder.Valid() || PayableType("invoice").Valid() {
		t.Error("PayableType.Valid tidak sesuai")
	}
	if !PaymentActive.Valid() || !PaymentVoided.Valid() || PaymentStatus("paid").Valid() {
		t.Error("PaymentStatus.Valid tidak sesuai")
	}
}
