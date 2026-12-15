package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCartTotals(t *testing.T) {
	tests := []struct {
		name      string
		subtotal  int
		itemCount int
		coupon    string
		discount  int
		vat       int
		shipping  int
		total     int
		couponOK  bool
	}{
		{"no coupon below free-shipping", 1000, 2, "", 0, 50, 60, 1110, true},
		{"NILANG20", 1000, 2, "nilang20", 200, 40, 60, 900, true},
		{"ONURON500", 1000, 1, "ONURON500", 500, 25, 60, 585, true},
		{"FREESHIP", 1000, 1, "FREESHIP", 0, 50, 0, 1050, true},
		{"free shipping at 3000", 3000, 3, "", 0, 150, 0, 3150, true},
		{"unknown coupon is rejected", 1000, 1, "NOPE", 0, 50, 60, 1110, false},
		{"empty cart has zero total", 1000, 0, "", 0, 50, 0, 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			discount, vat, shipping, total, couponOK := cartTotals(tc.subtotal, tc.itemCount, tc.coupon)
			if discount != tc.discount || vat != tc.vat || shipping != tc.shipping || total != tc.total || couponOK != tc.couponOK {
				t.Fatalf(
					"cartTotals(%d, %d, %q) = (%d, %d, %d, %d, %v), want (%d, %d, %d, %d, %v)",
					tc.subtotal, tc.itemCount, tc.coupon,
					discount, vat, shipping, total, couponOK,
					tc.discount, tc.vat, tc.shipping, tc.total, tc.couponOK,
				)
			}
		})
	}
}

func TestIsLocalOrigin(t *testing.T) {
	allowed := []string{"http://localhost", "http://localhost:3000", "http://127.0.0.1:8080"}
	for _, origin := range allowed {
		if !isLocalOrigin(origin) {
			t.Fatalf("isLocalOrigin(%q) = false, want true", origin)
		}
	}

	blocked := []string{"", "https://evil.example", "http://localhost.evil.example", "null"}
	for _, origin := range blocked {
		if isLocalOrigin(origin) {
			t.Fatalf("isLocalOrigin(%q) = true, want false", origin)
		}
	}
}

func withTestCatalog(t *testing.T) {
	t.Helper()
	productsMu.Lock()
	old := products
	products = []Product{{ID: "p1", Title: "Test", Price: 100, Stock: 2}}
	productsMu.Unlock()
	t.Cleanup(func() {
		productsMu.Lock()
		products = old
		productsMu.Unlock()
	})
}

func postCheckout(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/checkout", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handleCheckout(rec, req)
	return rec
}

func TestCheckoutValidatesItemsAndStock(t *testing.T) {
	withTestCatalog(t)

	if rec := postCheckout(t, `{"items":[]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty cart status = %d, want 400", rec.Code)
	}
	if rec := postCheckout(t, `{"items":[{"id":"missing","qty":1}]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown product status = %d, want 400", rec.Code)
	}
	if rec := postCheckout(t, `{"items":[{"id":"p1","qty":3}]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("oversell status = %d, want 400", rec.Code)
	}
	if rec := postCheckout(t, `{"items":[{"id":"p1","qty":-1}]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("negative quantity status = %d, want 400", rec.Code)
	}

	if rec := postCheckout(t, `{"items":[{"id":"p1","qty":1}],"customer":{"name":"Test","phone":"123"}}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("short phone status = %d, want 400", rec.Code)
	}
	if rec := postCheckout(t, `{"items":[{"id":"p1","qty":1}],"customer":{"name":"Test","phone":"01711223344","address":"Dhaka, Bangladesh"},"paymentGateway":"bitcoin"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("unsupported gateway status = %d, want 400", rec.Code)
	}

	rec := postCheckout(t, `{"items":[{"id":"p1","qty":2}],"customer":{"name":"Test","phone":"01711223344","address":"Dhaka, Bangladesh"},"paymentGateway":"cod"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid checkout status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	var response struct {
		Success bool  `json:"success"`
		Order   Order `json:"order"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !response.Success {
		t.Fatal("success = false, want true")
	}
	// 2 x 100 + 5% VAT (10) + 60 shipping = 270, computed server-side.
	if response.Order.Total != 270 || response.Order.Subtotal != 200 || response.Order.VAT != 10 {
		t.Fatalf("order totals = %+v, want subtotal 200, vat 10, total 270", response.Order)
	}
}

func TestCheckoutRejectsNonPost(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/checkout", nil)
	rec := httptest.NewRecorder()
	handleCheckout(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET status = %d, want 405", rec.Code)
	}
}
