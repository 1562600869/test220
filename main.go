package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Supplier struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Contact     string `json:"contact"`
	Rating      int    `json:"rating"`
	PaymentDays int    `json:"payment_days"`
	Category    string `json:"category"`
}

type Product struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	SKU         string `json:"sku"`
	Category    string `json:"category"`
	Unit        string `json:"unit"`
	Price       float64 `json:"price"`
	SupplierID  int    `json:"supplier_id"`
}

type PurchaseOrder struct {
	ID               int       `json:"id"`
	OrderNo          string    `json:"order_no"`
	SupplierID       int       `json:"supplier_id"`
	SupplierName     string    `json:"supplier_name"`
	ProductID        int       `json:"product_id"`
	ProductName      string    `json:"product_name"`
	Quantity         int       `json:"quantity"`
	UnitPrice        float64   `json:"unit_price"`
	TotalAmount      float64   `json:"total_amount"`
	ExpectedDelivery time.Time `json:"expected_delivery"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Inventory struct {
	ID             int     `json:"id"`
	ProductID      int     `json:"product_id"`
	ProductName    string  `json:"product_name"`
	CurrentStock   int     `json:"current_stock"`
	SafetyStock    int     `json:"safety_stock"`
	Unit           string  `json:"unit"`
	BelowSafety    bool    `json:"below_safety"`
}

type InventoryLog struct {
	ID          int       `json:"id"`
	ProductID   int       `json:"product_id"`
	ProductName string    `json:"product_name"`
	Type        string    `json:"type"`
	Quantity    int       `json:"quantity"`
	StockBefore int       `json:"stock_before"`
	StockAfter  int       `json:"stock_after"`
	Reference   string    `json:"reference"`
	CreatedAt   time.Time `json:"created_at"`
}

type Receipt struct {
	ID           int       `json:"id"`
	OrderID      int       `json:"order_id"`
	OrderNo      string    `json:"order_no"`
	ProductID    int       `json:"product_id"`
	ProductName  string    `json:"product_name"`
	Quantity     int       `json:"quantity"`
	ReceivedQty  int       `json:"received_qty"`
	ReceivedAt   time.Time `json:"received_at"`
}

type SupplierEvaluation struct {
	SupplierID      int     `json:"supplier_id"`
	SupplierName    string  `json:"supplier_name"`
	OnTimeRate      float64 `json:"on_time_rate"`
	QualityRate     float64 `json:"quality_rate"`
	PriceStability  float64 `json:"price_stability"`
	OverallScore    float64 `json:"overall_score"`
}

type RestockSuggestion struct {
	ProductID      int     `json:"product_id"`
	ProductName    string  `json:"product_name"`
	CurrentStock   int     `json:"current_stock"`
	SafetyStock    int     `json:"safety_stock"`
	SuggestedQty   int     `json:"suggested_qty"`
	BestSupplierID int     `json:"best_supplier_id"`
	BestSupplier   string  `json:"best_supplier"`
}

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./supply_chain.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	initDB()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/index.html")
	})
	http.HandleFunc("/api/suppliers", suppliersHandler)
	http.HandleFunc("/api/suppliers/", supplierHandler)
	http.HandleFunc("/api/products", productsHandler)
	http.HandleFunc("/api/products/", productHandler)
	http.HandleFunc("/api/orders", ordersHandler)
	http.HandleFunc("/api/orders/", orderHandler)
	http.HandleFunc("/api/orders/status/", orderStatusHandler)
	http.HandleFunc("/api/receipts", receiptsHandler)
	http.HandleFunc("/api/inventory", inventoryHandler)
	http.HandleFunc("/api/inventory/logs", inventoryLogsHandler)
	http.HandleFunc("/api/evaluations", evaluationsHandler)
	http.HandleFunc("/api/restock-suggestions", restockSuggestionsHandler)

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	fmt.Println("Server starting at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func initDB() {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS suppliers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			contact TEXT,
			rating INTEGER DEFAULT 3,
			payment_days INTEGER DEFAULT 30,
			category TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS products (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			sku TEXT UNIQUE,
			category TEXT,
			unit TEXT DEFAULT '件',
			price REAL,
			supplier_id INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (supplier_id) REFERENCES suppliers(id)
		)`,
		`CREATE TABLE IF NOT EXISTS purchase_orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_no TEXT UNIQUE,
			supplier_id INTEGER,
			product_id INTEGER,
			quantity INTEGER,
			received_qty INTEGER DEFAULT 0,
			unit_price REAL,
			total_amount REAL,
			expected_delivery DATETIME,
			actual_delivery DATETIME,
			status TEXT DEFAULT 'draft',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (supplier_id) REFERENCES suppliers(id),
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
		`CREATE TABLE IF NOT EXISTS inventory (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			product_id INTEGER UNIQUE,
			current_stock INTEGER DEFAULT 0,
			safety_stock INTEGER DEFAULT 10,
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
		`CREATE TABLE IF NOT EXISTS inventory_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			product_id INTEGER,
			type TEXT,
			quantity INTEGER,
			stock_before INTEGER,
			stock_after INTEGER,
			reference TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
		`CREATE TABLE IF NOT EXISTS receipts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER,
			product_id INTEGER,
			quantity INTEGER,
			received_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (order_id) REFERENCES purchase_orders(id),
			FOREIGN KEY (product_id) REFERENCES products(id)
		)`,
	}

	for _, stmt := range statements {
		_, err := db.Exec(stmt)
		if err != nil {
			log.Printf("Error executing statement: %v", err)
		}
	}

	initSampleData()
}

func initSampleData() {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM suppliers").Scan(&count)
	if count > 0 {
		return
	}

	suppliers := []Supplier{
		{Name: "优质电子科技有限公司", Contact: "张总 13800138001", Rating: 5, PaymentDays: 30, Category: "电子元器件"},
		{Name: "诚信塑胶制品厂", Contact: "李经理 13900139002", Rating: 4, PaymentDays: 45, Category: "塑胶配件"},
		{Name: "华贸金属材料有限公司", Contact: "王总 13700137003", Rating: 4, PaymentDays: 30, Category: "金属材料"},
	}

	for _, s := range suppliers {
		result, _ := db.Exec("INSERT INTO suppliers (name, contact, rating, payment_days, category) VALUES (?, ?, ?, ?, ?)",
			s.Name, s.Contact, s.Rating, s.PaymentDays, s.Category)
		supplierID, _ := result.LastInsertId()

		if s.Name == "优质电子科技有限公司" {
			db.Exec("INSERT INTO products (name, sku, category, unit, price, supplier_id) VALUES (?, ?, ?, ?, ?, ?)",
				"芯片S805", "CHIP-001", "电子元器件", "个", 0.85, supplierID)
			db.Exec("INSERT INTO products (name, sku, category, unit, price, supplier_id) VALUES (?, ?, ?, ?, ?, ?)",
				"电阻100Ω", "RES-001", "电子元器件", "个", 0.05, supplierID)
			db.Exec("INSERT INTO products (name, sku, category, unit, price, supplier_id) VALUES (?, ?, ?, ?, ?, ?)",
				"电容10μF", "CAP-001", "电子元器件", "个", 0.12, supplierID)
		} else if s.Name == "诚信塑胶制品厂" {
			db.Exec("INSERT INTO products (name, sku, category, unit, price, supplier_id) VALUES (?, ?, ?, ?, ?, ?)",
				"塑料外壳A型", "CASE-A01", "塑胶配件", "套", 2.50, supplierID)
			db.Exec("INSERT INTO products (name, sku, category, unit, price, supplier_id) VALUES (?, ?, ?, ?, ?, ?)",
				"密封圈Φ20", "SEAL-20", "塑胶配件", "个", 0.30, supplierID)
		} else if s.Name == "华贸金属材料有限公司" {
			db.Exec("INSERT INTO products (name, sku, category, unit, price, supplier_id) VALUES (?, ?, ?, ?, ?, ?)",
				"不锈钢板1mm", "STEEL-1MM", "金属材料", "平方米", 85.00, supplierID)
			db.Exec("INSERT INTO products (name, sku, category, unit, price, supplier_id) VALUES (?, ?, ?, ?, ?, ?)",
				"铜线1.5mm", "COPPER-15", "金属材料", "米", 8.50, supplierID)
		}
	}

	rows, _ := db.Query("SELECT id FROM products")
	for rows.Next() {
		var productID int
		rows.Scan(&productID)
		db.Exec("INSERT INTO inventory (product_id, current_stock, safety_stock) VALUES (?, ?, ?)",
			productID, 50, 20)
	}
}

func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func suppliersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		rows, err := db.Query("SELECT id, name, contact, rating, payment_days, category FROM suppliers ORDER BY id DESC")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var suppliers []Supplier = []Supplier{}
	for rows.Next() {
		var s Supplier
		rows.Scan(&s.ID, &s.Name, &s.Contact, &s.Rating, &s.PaymentDays, &s.Category)
		suppliers = append(suppliers, s)
	}
	respondJSON(w, suppliers)

	case "POST":
		var s Supplier
		json.NewDecoder(r.Body).Decode(&s)
		result, err := db.Exec("INSERT INTO suppliers (name, contact, rating, payment_days, category) VALUES (?, ?, ?, ?, ?)",
			s.Name, s.Contact, s.Rating, s.PaymentDays, s.Category)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		id, _ := result.LastInsertId()
		s.ID = int(id)
		respondJSON(w, s)
	}
}

func supplierHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/suppliers/"):]
	id, _ := strconv.Atoi(idStr)

	switch r.Method {
	case "PUT":
		var s Supplier
		json.NewDecoder(r.Body).Decode(&s)
		_, err := db.Exec("UPDATE suppliers SET name=?, contact=?, rating=?, payment_days=?, category=? WHERE id=?",
			s.Name, s.Contact, s.Rating, s.PaymentDays, s.Category, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.ID = id
		respondJSON(w, s)

	case "DELETE":
		_, err := db.Exec("DELETE FROM suppliers WHERE id=?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]bool{"success": true})
	}
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		rows, err := db.Query(`SELECT p.id, p.name, p.sku, p.category, p.unit, p.price, p.supplier_id, s.name 
			FROM products p LEFT JOIN suppliers s ON p.supplier_id = s.id ORDER BY p.id DESC`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type ProductWithSupplier struct {
			Product
			SupplierName string `json:"supplier_name"`
		}
		var products []ProductWithSupplier = []ProductWithSupplier{}
		for rows.Next() {
			var p ProductWithSupplier
			rows.Scan(&p.ID, &p.Name, &p.SKU, &p.Category, &p.Unit, &p.Price, &p.SupplierID, &p.SupplierName)
			products = append(products, p)
		}
		respondJSON(w, products)

	case "POST":
		var p Product
		json.NewDecoder(r.Body).Decode(&p)
		result, err := db.Exec("INSERT INTO products (name, sku, category, unit, price, supplier_id) VALUES (?, ?, ?, ?, ?, ?)",
			p.Name, p.SKU, p.Category, p.Unit, p.Price, p.SupplierID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		id, _ := result.LastInsertId()
		p.ID = int(id)
		db.Exec("INSERT INTO inventory (product_id, current_stock, safety_stock) VALUES (?, 0, 10)", p.ID)
		respondJSON(w, p)
	}
}

func productHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/products/"):]
	id, _ := strconv.Atoi(idStr)

	switch r.Method {
	case "PUT":
		var p Product
		json.NewDecoder(r.Body).Decode(&p)
		_, err := db.Exec("UPDATE products SET name=?, sku=?, category=?, unit=?, price=?, supplier_id=? WHERE id=?",
			p.Name, p.SKU, p.Category, p.Unit, p.Price, p.SupplierID, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		p.ID = id
		respondJSON(w, p)

	case "DELETE":
		_, err := db.Exec("DELETE FROM products WHERE id=?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		db.Exec("DELETE FROM inventory WHERE product_id=?", id)
		respondJSON(w, map[string]bool{"success": true})
	}
}

func ordersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		rows, err := db.Query(`SELECT o.id, o.order_no, o.supplier_id, s.name, o.product_id, p.name, 
			o.quantity, o.unit_price, o.total_amount, o.expected_delivery, o.status, o.created_at, o.updated_at
			FROM purchase_orders o 
			LEFT JOIN suppliers s ON o.supplier_id = s.id 
			LEFT JOIN products p ON o.product_id = p.id 
			ORDER BY o.id DESC`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var orders []PurchaseOrder = []PurchaseOrder{}
		for rows.Next() {
			var o PurchaseOrder
			var expectedDelivery string
			var createdAt, updatedAt string
			rows.Scan(&o.ID, &o.OrderNo, &o.SupplierID, &o.SupplierName, &o.ProductID, &o.ProductName,
				&o.Quantity, &o.UnitPrice, &o.TotalAmount, &expectedDelivery, &o.Status, &createdAt, &updatedAt)
			o.ExpectedDelivery, _ = time.Parse("2006-01-02 15:04:05", expectedDelivery)
			o.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
			o.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
			orders = append(orders, o)
		}
		respondJSON(w, orders)

	case "POST":
		var o PurchaseOrder
		json.NewDecoder(r.Body).Decode(&o)
		orderNo := fmt.Sprintf("PO%04d%02d%02d%06d",
			time.Now().Year(), time.Now().Month(), time.Now().Day(), time.Now().Unix()%1000000)
		total := float64(o.Quantity) * o.UnitPrice
		_, err := db.Exec(`INSERT INTO purchase_orders 
			(order_no, supplier_id, product_id, quantity, unit_price, total_amount, expected_delivery, status)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'draft')`,
			orderNo, o.SupplierID, o.ProductID, o.Quantity, o.UnitPrice, total, o.ExpectedDelivery.Format("2006-01-02 15:04:05"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]string{"order_no": orderNo, "status": "draft"})
	}
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/orders/"):]
	id, _ := strconv.Atoi(idStr)

	if r.Method == "DELETE" {
		_, err := db.Exec("DELETE FROM purchase_orders WHERE id=?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]bool{"success": true})
	}
}

func orderStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PUT" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	parts := splitPath(r.URL.Path)
	if len(parts) < 4 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	id, _ := strconv.Atoi(parts[2])
	status := parts[3]

	var validStatuses = map[string]bool{"draft": true, "submitted": true, "confirmed": true, "shipped": true, "received": true}
	if !validStatuses[status] {
		http.Error(w, "Invalid status", http.StatusBadRequest)
		return
	}

	_, err := db.Exec("UPDATE purchase_orders SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?", status, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, map[string]bool{"success": true})
}

func splitPath(path string) []string {
	var parts []string
	var current string
	for _, c := range path {
		if c == '/' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

func receiptsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		rows, err := db.Query(`SELECT r.id, r.order_id, o.order_no, r.product_id, p.name, r.quantity, r.received_at
			FROM receipts r 
			LEFT JOIN purchase_orders o ON r.order_id = o.id 
			LEFT JOIN products p ON r.product_id = p.id 
			ORDER BY r.id DESC`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var receipts []Receipt = []Receipt{}
		for rows.Next() {
			var r Receipt
			var receivedAt string
			rows.Scan(&r.ID, &r.OrderID, &r.OrderNo, &r.ProductID, &r.ProductName, &r.Quantity, &receivedAt)
			r.ReceivedAt, _ = time.Parse("2006-01-02 15:04:05", receivedAt)
			receipts = append(receipts, r)
		}
		respondJSON(w, receipts)

	case "POST":
		var rec Receipt
		json.NewDecoder(r.Body).Decode(&rec)

		tx, err := db.Begin()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec("UPDATE purchase_orders SET received_qty = received_qty + ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
			rec.Quantity, rec.OrderID)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var currentStock int
		err = tx.QueryRow("SELECT current_stock FROM inventory WHERE product_id=?", rec.ProductID).Scan(&currentStock)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		newStock := currentStock + rec.Quantity
		_, err = tx.Exec("UPDATE inventory SET current_stock = ? WHERE product_id = ?", newStock, rec.ProductID)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		reference := fmt.Sprintf("收货单-%d", rec.OrderID)
		_, err = tx.Exec(`INSERT INTO inventory_logs 
			(product_id, type, quantity, stock_before, stock_after, reference)
			VALUES (?, 'receive', ?, ?, ?, ?)`,
			rec.ProductID, rec.Quantity, currentStock, newStock, reference)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec("INSERT INTO receipts (order_id, product_id, quantity) VALUES (?, ?, ?)",
			rec.OrderID, rec.ProductID, rec.Quantity)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var totalReceived int
		var orderQty int
		err = tx.QueryRow("SELECT received_qty, quantity FROM purchase_orders WHERE id=?", rec.OrderID).Scan(&totalReceived, &orderQty)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if totalReceived >= orderQty {
			_, err = tx.Exec("UPDATE purchase_orders SET status='received', actual_delivery=CURRENT_TIMESTAMP, updated_at=CURRENT_TIMESTAMP WHERE id=?", rec.OrderID)
			if err != nil {
				tx.Rollback()
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		err = tx.Commit()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]bool{"success": true})
	}
}

func inventoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		rows, err := db.Query(`SELECT i.id, i.product_id, p.name, i.current_stock, i.safety_stock, p.unit
			FROM inventory i 
			LEFT JOIN products p ON i.product_id = p.id 
			ORDER BY i.id DESC`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var inventory []Inventory = []Inventory{}
		for rows.Next() {
			var inv Inventory
			rows.Scan(&inv.ID, &inv.ProductID, &inv.ProductName, &inv.CurrentStock, &inv.SafetyStock, &inv.Unit)
			inv.BelowSafety = inv.CurrentStock < inv.SafetyStock
			inventory = append(inventory, inv)
		}
		respondJSON(w, inventory)
	} else if r.Method == "PUT" {
		var inv Inventory
		json.NewDecoder(r.Body).Decode(&inv)
		_, err := db.Exec("UPDATE inventory SET safety_stock=? WHERE product_id=?", inv.SafetyStock, inv.ProductID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]bool{"success": true})
	}
}

func inventoryLogsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT l.id, l.product_id, p.name, l.type, l.quantity, l.stock_before, l.stock_after, l.reference, l.created_at
		FROM inventory_logs l 
		LEFT JOIN products p ON l.product_id = p.id 
		ORDER BY l.id DESC LIMIT 100`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var logs []InventoryLog = []InventoryLog{}
	for rows.Next() {
		var l InventoryLog
		var createdAt string
		rows.Scan(&l.ID, &l.ProductID, &l.ProductName, &l.Type, &l.Quantity, &l.StockBefore, &l.StockAfter, &l.Reference, &createdAt)
		l.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		logs = append(logs, l)
	}
	respondJSON(w, logs)
}

func evaluationsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name FROM suppliers")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var evaluations []SupplierEvaluation = []SupplierEvaluation{}
	for rows.Next() {
		var eval SupplierEvaluation
		rows.Scan(&eval.SupplierID, &eval.SupplierName)

		var totalOrders int
		var onTimeOrders int
		db.QueryRow(`SELECT COUNT(*), 
			SUM(CASE WHEN julianday(actual_delivery) <= julianday(expected_delivery) THEN 1 ELSE 0 END) 
			FROM purchase_orders 
			WHERE supplier_id=? AND status='received' AND received_qty >= quantity`, 
			eval.SupplierID).Scan(&totalOrders, &onTimeOrders)
		if totalOrders > 0 {
			eval.OnTimeRate = float64(onTimeOrders) / float64(totalOrders) * 100
		} else {
			eval.OnTimeRate = 85
		}

		eval.QualityRate = 92
		eval.PriceStability = 88

		eval.OverallScore = eval.OnTimeRate*0.4 + eval.QualityRate*0.35 + eval.PriceStability*0.25
		evaluations = append(evaluations, eval)
	}
	respondJSON(w, evaluations)
}

func restockSuggestionsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT i.product_id, p.name, i.current_stock, i.safety_stock, p.supplier_id, s.name
		FROM inventory i 
		LEFT JOIN products p ON i.product_id = p.id 
		LEFT JOIN suppliers s ON p.supplier_id = s.id 
		WHERE i.current_stock < i.safety_stock
		ORDER BY i.current_stock ASC`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var suggestions []RestockSuggestion = []RestockSuggestion{}
	for rows.Next() {
		var s RestockSuggestion
		rows.Scan(&s.ProductID, &s.ProductName, &s.CurrentStock, &s.SafetyStock, &s.BestSupplierID, &s.BestSupplier)

		var avgPurchaseQty int
		db.QueryRow(`SELECT IFNULL(AVG(quantity), 0) FROM purchase_orders 
			WHERE product_id = ? AND status NOT IN ('cancelled', 'draft')`, s.ProductID).Scan(&avgPurchaseQty)

		minRequired := s.SafetyStock - s.CurrentStock
		if avgPurchaseQty > minRequired {
			s.SuggestedQty = avgPurchaseQty
		} else {
			s.SuggestedQty = minRequired * 2
		}
		if s.SuggestedQty < 10 {
			s.SuggestedQty = 10
		}
		suggestions = append(suggestions, s)
	}
	respondJSON(w, suggestions)
}
