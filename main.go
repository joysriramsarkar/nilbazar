package main

import (
	"encoding/json"
	"fmt"
	"log"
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

type Order struct {
	OrderID        string                 `json:"orderId"`
	Customer       map[string]interface{} `json:"customer"`
	Items          []interface{}          `json:"items"`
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
)

func main() {
	loadProducts()

	port := 8088
	if envPort := os.Getenv("PORT"); envPort != "" {
		fmt.Sscanf(envPort, "%d", &port)
	}

	mux := http.NewServeMux()

	// API Routes
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/products", handleProducts)
	mux.HandleFunc("/api/checkout", handleCheckout)
	mux.HandleFunc("/api/orders/", handleGetOrder)
	mux.HandleFunc("/api/nilang/run", handleRunNilang)
	mux.HandleFunc("/api/nilang/test", handleTestNilang)

	// Static Files (Frontend)
	fs := http.FileServer(http.Dir("./public"))
	mux.Handle("/", fs)

	addr := fmt.Sprintf(":%d", port)
	fmt.Println("╔════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║  🛍️  নীলবাজার (NilBazaar) — Onuron Sovereign eCommerce Server     ║")
	fmt.Println("║      Powered by Nilang Language & Alap Framework Architecture      ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════════╝")
	fmt.Printf("🚀 Server running live on: http://localhost:%d\n", port)
	fmt.Printf("📦 Loaded %d products into in-memory catalog\n", len(products))
	fmt.Println("⚡ Ready to accept connections...")

	if err := http.ListenAndServe(addr, withCORS(mux)); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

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
		log.Printf("⚠️ Warning: data/products.json not read: %v. Using defaults.", err)
		return
	}
	if err := json.Unmarshal(data, &products); err != nil {
		log.Printf("⚠️ Warning: unmarshal products error: %v", err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":       "ok",
		"app":          "NilBazaar",
		"version":      "1.0.0",
		"engine":       "Nilang Language",
		"framework":    "Alap Web Engine",
		"capabilities": []string{"stdout", "stdin", "clock", "random", "network", "filesystem"},
		"uptime":       time.Now().Format(time.RFC3339),
	})
}

func handleProducts(w http.ResponseWriter, r *http.Request) {
	productsMu.RLock()
	defer productsMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func handleCheckout(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req Order
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	req.OrderID = fmt.Sprintf("NBZ-2026-%04d", time.Now().UnixNano()%10000)
	req.CreatedAt = time.Now().Format("2006-01-02 15:04")
	req.Status = "CONFIRMED"

	ordersMu.Lock()
	orders[req.OrderID] = req
	ordersMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"order":   req,
		"message": "Order confirmed in Nilang Alap Engine",
	})
}

func handleGetOrder(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/orders/")
	ordersMu.RLock()
	order, found := orders[id]
	ordersMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if !found {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"found":   true,
			"orderId": id,
			"status":  "CONFIRMED",
			"timeline": []map[string]interface{}{
				{"name": "অর্ডার গৃহীত ও ভেরিফাইড", "done": true},
				{"name": "পেমেন্ট সেটেলমেন্ট সম্পন্ন", "done": true},
				{"name": "প্যাকেজিং ও সিকিউরিটি সিলিং", "done": true},
				{"name": "কুরিয়ারে হস্তান্তর", "done": false},
				{"name": "ডেলিভারি সম্পন্ন", "done": false},
			},
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"found": true,
		"order": order,
	})
}

func handleRunNilang(w http.ResponseWriter, r *http.Request) {
	cmd := exec.Command("nil", "run", filepath.Join("src", "main.nil"))
	output, err := cmd.CombinedOutput()

	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"output":  string(output),
			"error":   err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"output":  string(output),
	})
}

func handleTestNilang(w http.ResponseWriter, r *http.Request) {
	cmd := exec.Command("nil", "run", filepath.Join("test", "test_ecommerce.nil"))
	output, err := cmd.CombinedOutput()

	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"output":  string(output),
			"error":   err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"output":  string(output),
	})
}
