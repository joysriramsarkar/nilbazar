package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Product struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	TitleBn       string   `json:"titleBn"`
	Category      string   `json:"category"`
	Price         int      `json:"price"`
	OriginalPrice int      `json:"originalPrice"`
	Stock         int      `json:"stock"`
	Rating        float64  `json:"rating"`
	ReviewsCount  int      `json:"reviewsCount"`
	Badge         string   `json:"badge"`
	Icon          string   `json:"icon"`
	Description   string   `json:"description"`
	Specs         []string `json:"specs"`
}

type CheckoutItemReq struct {
	ID        string `json:"id"`
	ProductID string `json:"productId"`
	Qty       int    `json:"qty"`
	Quantity  int    `json:"quantity"`
}

type CheckoutRequest struct {
	Customer       map[string]interface{} `json:"customer"`
	Items          []CheckoutItemReq      `json:"items"`
	CouponCode     string                 `json:"couponCode"`
	PaymentGateway string                 `json:"paymentGateway"`
	Total          *int                   `json:"total,omitempty"`
	Subtotal       *int                   `json:"subtotal,omitempty"`
}

type OrderItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Price int    `json:"price"`
	Qty   int    `json:"qty"`
	Icon  string `json:"icon"`
}

type Order struct {
	OrderID        string                 `json:"orderId"`
	Customer       map[string]interface{} `json:"customer"`
	Items          []OrderItem            `json:"items"`
	Subtotal       int                    `json:"subtotal"`
	Discount       int                    `json:"discount"`
	CouponCode     string                 `json:"couponCode"`
	VAT            int                    `json:"vat"`
	Shipping       int                    `json:"shipping"`
	Total          int                    `json:"total"`
	PaymentGateway string                 `json:"paymentGateway"`
	CreatedAt      string                 `json:"createdAt"`
	Status         string                 `json:"status"`
}

var (
	productsMu sync.RWMutex
	products   []Product
	ordersMu   sync.RWMutex
	orders     = make(map[string]Order)
	orderSeqMu sync.Mutex
	orderSeq   int64
)

func newOrderID() string {
	orderSeqMu.Lock()
	orderSeq++
	seq := orderSeq
	orderSeqMu.Unlock()
	b := make([]byte, 4)
	suffix := "00000000"
	if _, err := rand.Read(b); err == nil {
		suffix = hex.EncodeToString(b)
	}
	return fmt.Sprintf("NBZ-2026-%06d-%s", seq, suffix)
}

func main() {
	loadProducts()
	port := "8088"
	if v := os.Getenv("PORT"); v != "" {
		port = v
	}
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/products", handleProducts)
	mux.HandleFunc("/api/checkout", handleCheckout)
	mux.HandleFunc("/api/orders/", handleGetOrder)
	mux.HandleFunc("/api/nilang/run", handleRunNilang)
	mux.HandleFunc("/api/nilang/test", handleTestNilang)
	fs := http.FileServer(http.Dir("./public"))
	mux.Handle("/", fs)
	addr := net.JoinHostPort(host, port)
	fmt.Printf("NilBazaar server on http://%s (products: %d)\n", addr, len(products))
	srv := &http.Server{Addr: addr, Handler: withCORS(mux), ReadHeaderTimeout: 10 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func isLocalOrigin(origin string) bool {
	if origin == "" {
		return false
	}
	return origin == "http://localhost" || origin == "http://127.0.0.1" ||
		strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:")
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); isLocalOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Nilbazar-Token")
		}
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loadProducts() {
	productsMu.Lock()
	defer productsMu.Unlock()
	data, err := os.ReadFile("./data/products.json")
	if err != nil {
		log.Printf("Warning: data/products.json not read: %v", err)
		return
	}
	if err := json.Unmarshal(data, &products); err != nil {
		log.Printf("Warning: unmarshal products error: %v", err)
	}
}

func catalogByID() map[string]Product {
	productsMu.RLock()
	defer productsMu.RUnlock()
	m := make(map[string]Product, len(products))
	for _, p := range products {
		m[p.ID] = p
	}
	return m
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "app": "NilBazaar", "version": "1.0.0"})
}

func handleProducts(w http.ResponseWriter, r *http.Request) {
	productsMu.RLock()
	defer productsMu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// cartTotals ports src/domain/cart.nil + coupon.nil: VAT 5%, free shipping >=3000, coupons NILANG20/ONURON500/FREESHIP.
func cartTotals(subtotal, itemCount int, coupon string) (discount, vat, shipping, total int, couponOK bool) {
	coupon = strings.ToUpper(strings.TrimSpace(coupon))
	switch coupon {
	case "":
		couponOK = true
	case "NILANG20":
		discount = (subtotal * 20) / 100
		couponOK = true
	case "ONURON500":
		discount = 500
		if subtotal < 500 {
			discount = subtotal
		}
		couponOK = true
	case "FREESHIP":
		couponOK = true
	}
	discounted := subtotal - discount
	if discounted < 0 {
		discounted = 0
	}
	vat = (discounted * 5) / 100
	if itemCount == 0 || discounted >= 3000 || coupon == "FREESHIP" {
		shipping = 0
	} else {
		shipping = 60
	}
	if itemCount == 0 {
		total = 0
	} else {
		total = discounted + vat + shipping
	}
	return
}

func handleCheckout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req CheckoutRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid JSON payload"})
		return
	}
	if len(req.Items) == 0 {
		writeJSON(w, 400, map[string]interface{}{"success": false, "error": "cart is empty"})
		return
	}
	// Validate the customer and payment method server-side: the browser is
	// not the authority for what a valid order looks like.
	custName, _ := req.Customer["name"].(string)
	custPhone, _ := req.Customer["phone"].(string)
	custAddr, _ := req.Customer["address"].(string)
	if len(strings.TrimSpace(custName)) < 2 {
		writeJSON(w, 400, map[string]interface{}{"success": false, "error": "customer name is required"})
		return
	}
	if len(strings.TrimSpace(custPhone)) < 11 {
		writeJSON(w, 400, map[string]interface{}{"success": false, "error": "a valid 11-digit phone number is required"})
		return
	}
	if len(strings.TrimSpace(custAddr)) < 5 {
		writeJSON(w, 400, map[string]interface{}{"success": false, "error": "a detailed delivery address is required"})
		return
	}
	switch req.PaymentGateway {
	case "", "cod", "bkash", "nagad", "onuronpay", "card":
	default:
		writeJSON(w, 400, map[string]interface{}{"success": false, "error": "unsupported payment gateway"})
		return
	}
	coupon := strings.ToUpper(strings.TrimSpace(req.CouponCode))
	if coupon != "" && coupon != "NILANG20" && coupon != "ONURON500" && coupon != "FREESHIP" {
		writeJSON(w, 400, map[string]interface{}{"success": false, "error": "invalid coupon code"})
		return
	}
	catalog := catalogByID()
	var items []OrderItem
	subtotal, count := 0, 0
	seen := map[string]int{}
	for _, it := range req.Items {
		id := it.ID
		if id == "" {
			id = it.ProductID
		}
		qty := it.Qty
		if qty == 0 {
			qty = it.Quantity
		}
		if id == "" || qty <= 0 || qty > 999 {
			writeJSON(w, 400, map[string]interface{}{"success": false, "error": "invalid item id/quantity"})
			return
		}
		p, ok := catalog[id]
		if !ok {
			writeJSON(w, 400, map[string]interface{}{"success": false, "error": "unknown product: " + id})
			return
		}
		seen[id] += qty
		if seen[id] > p.Stock {
			writeJSON(w, 400, map[string]interface{}{"success": false, "error": "insufficient stock for " + id})
			return
		}
		items = append(items, OrderItem{ID: p.ID, Title: p.Title, Price: p.Price, Qty: qty, Icon: p.Icon})
		subtotal += p.Price * qty
		count += qty
	}
	discount, vat, shipping, total, _ := cartTotals(subtotal, count, coupon)
	order := Order{
		OrderID: newOrderID(), Customer: req.Customer, Items: items,
		Subtotal: subtotal, Discount: discount, CouponCode: coupon, VAT: vat, Shipping: shipping, Total: total,
		PaymentGateway: req.PaymentGateway, CreatedAt: time.Now().Format(time.RFC3339), Status: "CONFIRMED",
	}
	if order.Customer == nil {
		order.Customer = map[string]interface{}{}
	}
	ordersMu.Lock()
	orders[order.OrderID] = order
	ordersMu.Unlock()
	writeJSON(w, 200, map[string]interface{}{"success": true, "order": order})
}

func handleGetOrder(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/orders/")
	ordersMu.RLock()
	order, found := orders[id]
	ordersMu.RUnlock()
	if !found {
		writeJSON(w, 404, map[string]interface{}{"found": false, "orderId": id, "error": "order not found"})
		return
	}
	writeJSON(w, 200, map[string]interface{}{
		"found": true, "order": order, "orderId": order.OrderID, "status": order.Status,
		"timeline": []map[string]interface{}{
			{"name": "Order received", "done": true},
			{"name": "Payment settlement (SIMULATED)", "done": true},
			{"name": "Packaging", "done": false},
			{"name": "Courier handover", "done": false},
			{"name": "Delivered", "done": false},
		},
	})
}

func guardNilang(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	if os.Getenv("NILBAZAR_ENABLE_NILANG") != "1" {
		writeJSON(w, 403, map[string]interface{}{"success": false, "error": "nilang endpoints disabled; set NILBAZAR_ENABLE_NILANG=1"})
		return false
	}
	if tok := os.Getenv("NILBAZAR_TOKEN"); tok != "" {
		got := r.Header.Get("X-Nilbazar-Token")
		if subtle.ConstantTimeCompare([]byte(got), []byte(tok)) != 1 {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return false
		}
	} else {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || (host != "127.0.0.1" && host != "::1") {
			http.Error(w, "Forbidden: localhost only", http.StatusForbidden)
			return false
		}
	}
	return true
}

func runNilangFile(w http.ResponseWriter, r *http.Request, file string) {
	if !guardNilang(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nil", "run", filepath.Clean(file))
	output, err := cmd.CombinedOutput()
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "output": string(output), "error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "output": string(output)})
}

func handleRunNilang(w http.ResponseWriter, r *http.Request) {
	runNilangFile(w, r, filepath.Join("src", "main.nil"))
}
func handleTestNilang(w http.ResponseWriter, r *http.Request) {
	runNilangFile(w, r, filepath.Join("test", "test_ecommerce.nil"))
}
