package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/ledongthuc/pdf"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"

	storage_go "github.com/supabase-community/storage-go"
	xlsx "github.com/tealeg/xlsx/v3"
	"google.golang.org/genai"
)

var db *pgxpool.Pool

func main() {
	var err error
	if err := godotenv.Load(); err != nil {
		log.Println("ENV failed to load in main: ", err.Error())
	}
	dbURL := os.Getenv("DATABASE_URL") //DATABASE_URL = NEON | DOCKER_URL = Docker service named "database"
	if dbURL == "" {
		dbURL = os.Getenv("DOCKER_URL")
	}
	db, err = pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal("Failed to connect to db: ", err)
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World!")
	})
	defer db.Close()
	http.HandleFunc("/add/work-entry", addWorkEntry)
	http.HandleFunc("/add/maintenance-schedule", addMaintenanceEntry)
	http.HandleFunc("/add/quotation", addQuotationsEntry)
	http.HandleFunc("/add/accounts-payable", addBillEntry)
	http.HandleFunc("/add/expenses", addExpensesEntry)
	http.HandleFunc("/add/employees", addEmployees)
	http.HandleFunc("/add/invoice", uploadFile)
	http.HandleFunc("/add/project/{projectId}", addProject)
	http.HandleFunc("/add/labour/{projectId}", addLabour)
	http.HandleFunc("/add/material/{projectId}", addMaterial)
	http.HandleFunc("/get/work-entry", getWorkEntry)
	http.HandleFunc("/get/maintenance", getMaintenanceEntry)
	http.HandleFunc("/get/quotations", getQuotationsEntry)
	http.HandleFunc("/get/accounts-payable", getBills)
	http.HandleFunc("/get/expenses", getExpenses)
	http.HandleFunc("/get/employees", getEmployees)
	http.HandleFunc("/get/projects", getProjects)
	http.HandleFunc("/get/labour", getLabour)
	http.HandleFunc("/get/materials", getMaterials)
	http.HandleFunc("/get/dispatch-board", getDispatchBoard)
	http.HandleFunc("/delete/work-entry/{id}", deleteWorkEntry)
	http.HandleFunc("/delete/maintenance-schedule/{id}", deleteMaintenanceEntry)
	http.HandleFunc("/delete/quotations/{id}", deleteQuotationsEntry)
	http.HandleFunc("/delete/accounts-payable/{id}", deleteBillsEntry)
	http.HandleFunc("/delete/expenses/{id}", deleteExpensesEntry)
	http.HandleFunc("/delete/employees/{id}", deleteEmployeesEntry)
	http.HandleFunc("/delete/projects/{id}", deleteProjectsEntry)
	http.HandleFunc("/edit/employees/{id}", editEmployees)
	http.HandleFunc("/extract/materials/invoice", extractMaterials)
	http.HandleFunc("/analyze/projects", analyzeProjects)
	http.HandleFunc("/analyze/materials/{id}", analyzeMaterials)
	http.HandleFunc("/analyze/labour", analyzeLabour)
	http.HandleFunc("/clear/file", clearFile)
	fmt.Println("Server listening on port 8080")
	// mux maps a type to a handler
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func addWorkEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	var body struct {
		Date    string `json:"date"`
		Worker  string `json:"worker"`
		Project string `json:"project"`
		Type    string `json:"type"`
		Hours   int    `json:"hours"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Println("Error encoding ", err)
		http.Error(w, err.Error(), 400)
		return
	}
	_, err := db.Exec(r.Context(), "INSERT INTO work_entry(user_id, date, worker, project_name, type, hours) VALUES($1, $2, $3, $4, $5, $6)", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5", body.Date, body.Worker, body.Project, body.Type, body.Hours)
	if err != nil {
		log.Println("Database insertion error ", err)
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(201)
}

func addMaintenanceEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "OPTIONS, POST")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	var body struct {
		Property  string `json:"property"`
		Client    string `json:"client"`
		Type      string `json:"type"`
		Frequency string `json:"frequency"`
		NextDue   string `json:"nextdue"`
		Assigned  string `json:"assigned"`
		Status    string `json:"status"`
		Notes     string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Println("Error encoding ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	_, err := db.Exec(r.Context(), "INSERT INTO maintenance(user_id, property, client, type, frequency, next_due, assigned, status, notes) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9)", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5", body.Property, body.Client, body.Type, body.Frequency, body.NextDue, body.Assigned, body.Status, body.Notes)
	if err != nil {
		log.Println("Database insertion error: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(201)
}

func addQuotationsEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	var body struct {
		Client    string `json:"client"`
		Date      string `json:"date"`
		Project   string `json:"project"`
		Status    string `json:"status"`
		Amount    int    `json:"amount"`
		Reference string `json:"reference"`
		SentVia   string `json:"sentVia"`
		Email     string `json:"email"`
		Phone     string `json:"phone"`
		Notes     string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Println("Error decoding ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	_, err := db.Exec(r.Context(), "INSERT INTO quotations(user_id, date, project, status, amount, reference, sent_via, notes, client, phone, email) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5", body.Date, body.Project, body.Status, body.Amount, body.Reference, body.SentVia, body.Notes, body.Client, body.Phone, body.Email)
	if err != nil {
		log.Println("Error inserting into db ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(201)
}

func addBillEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	var body struct {
		Due         string `json:"dueDate"`
		Supplier    string `json:"supplier"`
		Description string `json:"description"`
		Amount      int    `json:"amount"`
		Priority    string `json:"priority"`
		Status      string `json:"status"`
		PaidDate    string `json:"paidDate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Println("Error decoding body: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	_, err := db.Exec(r.Context(), "INSERT INTO bills(user_id, due, supplier, description, amount, priority, status, paid_date) VALUES($1, $2, $3, $4, $5, $6, $7, $8)", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5", body.Due, body.Supplier, body.Description, body.Amount, body.Priority, body.Status, body.PaidDate)
	if err != nil {
		log.Println("Error inserting into db: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(201)
}

func addExpensesEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	var body struct {
		Date        string  `json:"date"`
		Project     string  `json:"project"`
		Category    string  `json:"category"`
		Supplier    string  `json:"supplier"`
		Description string  `json:"description"`
		Amount      float64 `json:"amount"`
		GstType     string  `json:"gstType"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Println("Error decoding body: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	var ex_gst, inc_gst, gst float64
	if body.GstType == "Ex GST" {
		ex_gst = body.Amount
		gst = body.Amount * 0.1
		inc_gst = ex_gst + gst
	} else {
		inc_gst = body.Amount
		ex_gst = body.Amount / 1.1
		gst = inc_gst - ex_gst
	}
	_, err := db.Exec(r.Context(), "INSERT INTO expenses(user_id, date, project, category, supplier, description, gst_type, ex_gst, inc_gst, gst) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5", body.Date, body.Project, body.Category, body.Supplier, body.Description, body.GstType, ex_gst, inc_gst, gst)
	if err != nil {
		log.Println("Error inserting to the db: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(201)
}

func addEmployees(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	var body struct {
		Employee   string  `json:"employee"`
		NormalRate float64 `json:"normalRate"`
		OTRate     float64 `json:"otRate"`
		Payg       int     `json:"payg"`
		Super      int     `json:"super"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Println("Error decoding: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	if _, err := db.Exec(r.Context(), "INSERT INTO employees(user_id, employee, normal_rate, ot_rate, payg, super) VALUES($1, $2, $3, $4, $5, $6)", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5", body.Employee, body.NormalRate, body.OTRate, body.Payg, body.Super); err != nil {
		log.Println("Error inserting into table employees: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(201)
}

func addProject(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	projectId := r.PathValue("projectId")
	var body struct {
		Name             string  `json:"name"`
		Client           string  `json:"client"`
		Address          string  `json:"address"`
		BillingType      string  `json:"billingType"`
		ContractAmount   float64 `json:"contractAmount"`
		InitialVariation float64 `json:"initialVariation"`
		MaterialMarkup   int     `json:"materialMarkup"`
		LabourMarkup     int     `json:"labourMarkup"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Println("Error decoding json in addProject: ", err.Error())
		http.Error(w, err.Error(), 400)
	}
	_, err := db.Exec(r.Context(), "INSERT INTO projects(id, user_id, name, client, address, billing_type, contract_amount, initial_variation, material_markup, labour_markup) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)", projectId, "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5", body.Name, body.Client, body.Address, body.BillingType, body.ContractAmount, body.InitialVariation, body.MaterialMarkup, body.LabourMarkup)
	if err != nil {
		log.Println("Error inserting into db in addProject: ", err.Error())
		http.Error(w, err.Error(), 500)
	}
	w.WriteHeader(201)
}

func addLabour(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	projectId := r.PathValue("projectId")
	var body struct {
		Date     string  `json:"date"`
		Employee string  `json:"employee"`
		Type     string  `json:"type"`
		From     string  `json:"from_time"`
		To       string  `json:"to_time"`
		Hours    float64 `json:"hours"`
		Total    float64 `json:"total"`
		Notes    string  `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Println("Error decoding body in labour: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	_, err := db.Exec(r.Context(), "INSERT INTO labour(user_id, project_id, date, employee, type, from_time, to_time, hours, total, notes) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5", projectId, body.Date, body.Employee, body.Type, body.From, body.To, body.Hours, body.Total, body.Notes)
	if err != nil {
		log.Println("Error inserting into the labour table: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(201)
}

func addMaterial(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	projectId := r.PathValue("projectId")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	var body struct {
		Invoice     string  `json:"invoice"`
		Supplier    string  `json:"supplier"`
		ProductCode string  `json:"productCode"`
		Quantity    int     `json:"quantity"`
		Description string  `json:"description"`
		UnitPrice   float64 `json:"unit_price"`
		NetPrice    float64 `json:"net_price"`
		GST         float64 `json:"gst"`
		Total       float64 `json:"total"`
		Date        string  `json:"date"`
		IsVariation bool    `json:"is_variation"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Println("Error decoding body in addMaterial: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	_, err := db.Exec(r.Context(), "INSERT INTO materials(user_id, project_id, supplier, invoice, product_code, quantity, description, unit_price, net_price, gst, total, date, is_variation) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5", projectId, body.Supplier, body.Invoice, body.ProductCode, body.Quantity, body.Description, body.UnitPrice, body.NetPrice, body.GST, body.Total, body.Date, body.IsVariation)
	if err != nil {
		log.Println("Error inserting into db in addMaterial: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(201)
}

func addExcel(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
}

func deleteWorkEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	id := r.PathValue("id")
	_, err := db.Exec(r.Context(), "DELETE FROM work_entry WHERE id = $1", id)
	if err != nil {
		println("Error deleting work entry from db", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(201)
}

func deleteMaintenanceEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	id := r.PathValue("id")
	_, err := db.Exec(r.Context(), "DELETE FROM maintenance WHERE id = $1", id)
	if err != nil {
		println("Error deleting maintenance entry from db ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(201)
}

func deleteQuotationsEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	id := r.PathValue("id")
	_, err := db.Exec(r.Context(), "DELETE FROM quotations WHERE id = $1", id)
	if err != nil {
		log.Println("Error deleting quotations from db: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(201)
}

func deleteBillsEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Header", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	id := r.PathValue("id")
	_, err := db.Exec(r.Context(), "DELETE FROM bills WHERE id = $1", id)
	if err != nil {
		log.Println("Error deleting from accounts payable: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(201)
}

func deleteExpensesEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	id := r.PathValue("id")
	_, err := db.Exec(r.Context(), "DELETE FROM expenses WHERE id = $1", id)
	if err != nil {
		log.Println("Error deleting from db: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(201)
}

func deleteEmployeesEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	id := r.PathValue("id")
	_, err := db.Exec(r.Context(), "DELETE FROM employees WHERE id = $1", id)
	if err != nil {
		log.Println("Error deleting from employee table: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(201)
}

func deleteProjectsEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	id := r.PathValue("id")
	_, err := db.Exec(r.Context(), "DELETE FROM projects WHERE id = $1", id)
	if err != nil {
		log.Println("Error deleting from projects table: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(201)
}

func getMaintenanceEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	type MaintenanceEntry struct {
		ID        string `json:"id"`
		UserID    string `json:"user_id"`
		Property  string `json:"property"`
		Client    string `json:"client"`
		Type      string `json:"type"`
		Frequency string `json:"frequency"`
		NextDue   string `json:"next_due"`
		Assigned  string `json:"assigned"`
		Status    string `json:"status"`
		Notes     string `json:"notes"`
		UpdatedAt string `json:"updated_at"`
	}
	rows, err := db.Query(r.Context(), "SELECT id, user_id, property, client, type, frequency, next_due, assigned, status, notes FROM maintenance WHERE user_id = $1", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5")
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	entries := []MaintenanceEntry{}
	for rows.Next() {
		var e MaintenanceEntry
		rows.Scan(&e.ID, &e.UserID, &e.Property, &e.Client, &e.Type, &e.Frequency, &e.NextDue, &e.Assigned, &e.Status, &e.Notes)
		entries = append(entries, e)
	}
	defer rows.Close()
	json.NewEncoder(w).Encode(entries)
}

func getWorkEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	type WorkEntry struct {
		ID        string    `json:"id"`
		UserID    string    `json:"user_id"`
		Date      time.Time `json:"date"`
		Worker    string    `json:"worker"`
		Project   string    `json:"project_name"`
		Type      string    `json:"type"`
		Hours     int       `json:"hours"`
		UpdatedAt time.Time `json:"updated_at"`
	}
	rows, err := db.Query(r.Context(), "SELECT id, user_id, date, worker, project_name, type, hours, updated_at FROM work_entry WHERE user_id = $1", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5")
	if err != nil {
		http.Error(w, err.Error(), 400)
		println("Error with getting work entries: query ", err.Error())
		return
	}
	entries := []WorkEntry{}
	for rows.Next() {
		var e WorkEntry
		if err := rows.Scan(&e.ID, &e.UserID, &e.Date, &e.Worker, &e.Project, &e.Type, &e.Hours, &e.UpdatedAt); err != nil {
			println("Error with getting work entries: scan ", err.Error())
		}
		entries = append(entries, e)
	}
	defer rows.Close()
	json.NewEncoder(w).Encode(entries)
}

func getQuotationsEntry(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	type QuotationsEntry struct {
		ID        string    `json:"id"`
		UserID    string    `json:"user_id"`
		Date      string    `json:"date"`
		Project   string    `json:"project"`
		Status    string    `json:"status"`
		Amount    int       `json:"amount"`
		Reference string    `json:"reference"`
		SentVia   string    `json:"sent_via"`
		Notes     string    `json:"notes"`
		Client    string    `json:"client"`
		Phone     string    `json:"phone"`
		Email     string    `json:"email"`
		UpdatedAt time.Time `json:"updated_at"`
	}
	rows, err := db.Query(r.Context(), "SELECT id, user_id, date, project, status, amount, reference, sent_via, notes, client, phone, email, updated_at FROM quotations WHERE user_id = $1", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5")
	if err != nil {
		http.Error(w, err.Error(), 500)
		log.Println("Error getting data from database: ", err.Error())
		return
	}
	entries := []QuotationsEntry{}
	for rows.Next() {
		var e QuotationsEntry
		if err := rows.Scan(&e.ID, &e.UserID, &e.Date, &e.Project, &e.Status, &e.Amount, &e.Reference, &e.SentVia, &e.Notes, &e.Client, &e.Phone, &e.Email, &e.UpdatedAt); err != nil {
			log.Println("Error scanning rows: ", err.Error())
		}
		entries = append(entries, e)
	}
	defer rows.Close()
	json.NewEncoder(w).Encode(entries)
}

func getBills(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	type billsEntry struct {
		ID          string    `json:"id"`
		UserID      string    `json:"user_id"`
		Due         string    `json:"due"`
		Supplier    string    `json:"supplier"`
		Description string    `json:"description"`
		Amount      int       `json:"amount"`
		Priority    string    `json:"priority"`
		Status      string    `json:"status"`
		PaidDate    string    `json:"paid_date"`
		UpdatedAt   time.Time `json:"updated_at"`
	}
	rows, err := db.Query(r.Context(), "SELECT id, user_id, due, supplier, description, amount, priority, status, paid_date, updated_at FROM bills WHERE user_id = $1", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5")
	if err != nil {
		log.Println("Error querying db: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	entries := []billsEntry{}
	for rows.Next() {
		var e billsEntry
		if err := rows.Scan(&e.ID, &e.UserID, &e.Due, &e.Supplier, &e.Description, &e.Amount, &e.Priority, &e.Status, &e.PaidDate, &e.UpdatedAt); err != nil {
			log.Println("Error scanning rows: ", err.Error())
		}
		entries = append(entries, e)
	}
	defer rows.Close()
	json.NewEncoder(w).Encode(entries)
}

func getExpenses(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	type expensesType struct {
		ID          string    `json:"id"`
		UserID      string    `json:"user_id"`
		Date        string    `json:"date"`
		Project     string    `json:"project"`
		Category    string    `json:"category"`
		Supplier    string    `json:"supplier"`
		Description string    `json:"description"`
		GstType     string    `json:"gst_type"`
		UpdatedAt   time.Time `json:"updated_at"`
		ExGST       float64   `json:"ex_gst"`
		GST         float64   `json:"gst"`
		IncGST      float64   `json:"inc_gst"`
	}
	entries := []expensesType{}
	rows, err := db.Query(r.Context(), "SELECT id, user_id, date, project, category, supplier, description, gst_type, updated_at, ex_gst, gst, inc_gst FROM expenses WHERE user_id = $1", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5")
	if err != nil {
		log.Println("Error retrieving data: ", err.Error())
		http.Error(w, err.Error(), 500)
	}
	for rows.Next() {
		var e expensesType
		if err := rows.Scan(&e.ID, &e.UserID, &e.Date, &e.Project, &e.Category, &e.Supplier, &e.Description, &e.GstType, &e.UpdatedAt, &e.ExGST, &e.GST, &e.IncGST); err != nil {
			log.Println("Error scanning data: ", err.Error())
		}
		entries = append(entries, e)
	}
	defer rows.Close()
	json.NewEncoder(w).Encode(entries)
}

func getEmployees(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	type employeeType struct {
		ID         string  `json:"id"`
		UserID     string  `json:"user_id"`
		Employee   string  `json:"employee"`
		NormalRate float64 `json:"normal_rate"`
		OTRate     float64 `json:"ot_rate"`
		Payg       int     `json:"payg"`
		Super      int     `json:"super"`
	}
	rows, err := db.Query(r.Context(), "SELECT id, employee, normal_rate, ot_rate, payg, super FROM employees WHERE user_id = $1", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5")
	if err != nil {
		log.Println("Error retrieving data from the db: ", err.Error())
		http.Error(w, err.Error(), 500)
	}
	var entries = []employeeType{}
	for rows.Next() {
		var e employeeType
		if err := rows.Scan(&e.ID, &e.Employee, &e.NormalRate, &e.OTRate, &e.Payg, &e.Super); err != nil {
			log.Println("Error scanning rows: ", err.Error())
		}
		entries = append(entries, e)
	}
	json.NewEncoder(w).Encode(entries)
}

func getProjects(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	type projectType struct {
		ID               string    `json:"id"`
		UserID           string    `json:"user_id"`
		Name             string    `json:"name"`
		Client           string    `json:"client"`
		Address          string    `json:"address"`
		BillingType      string    `json:"billing_type"`
		ContractAmount   float64   `json:"contract_amount"`
		InitialVariation float64   `json:"initial_variation"`
		UpdatedAt        time.Time `json:"updated_at"`
		MaterialMarkup   float64   `json:"material_markup"`
		LabourMarkup     float64   `json:"labour_markup"`
	}
	rows, err := db.Query(r.Context(), "SELECT id, user_id, name, client, address, billing_type, contract_amount, initial_variation, updated_at, material_markup, labour_markup FROM projects WHERE user_id = $1 ORDER BY updated_at DESC", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5")
	if err != nil {
		log.Println("Error retrieving projects data at getProjects: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	var entries = []projectType{}
	for rows.Next() {
		var e projectType
		if err := rows.Scan(&e.ID, &e.UserID, &e.Name, &e.Client, &e.Address, &e.BillingType, &e.ContractAmount, &e.InitialVariation, &e.UpdatedAt, &e.MaterialMarkup, &e.LabourMarkup); err != nil {
			log.Println("Error scaning rows: ", err.Error())
			return
		}
		entries = append(entries, e)
	}
	json.NewEncoder(w).Encode(entries)
}

func getMaterials(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	type materialsType struct {
		ID          string  `json:"id"`
		UserID      string  `json:"user_id"`
		ProjectID   string  `json:"project_id"`
		Supplier    string  `json:"supplier"`
		Invoice     string  `json:"invoice"`
		ProductCode string  `json:"product_code"`
		Quantity    int     `json:"quantity"`
		Description string  `json:"description"`
		UnitPrice   float64 `json:"unit_price"`
		NetPrice    float64 `json:"net_price"`
		GST         float64 `json:"gst"`
		Total       float64 `json:"total"`
		Date        string  `json:"date"`
	}
	rows, err := db.Query(r.Context(), "SELECT id, user_id, project_id, supplier, invoice, product_code, quantity, description, unit_price, net_price, gst, total, date::text FROM materials WHERE user_id = $1", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5")
	if err != nil {
		log.Println("Error scanning rows in getMaterials: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	var entries = []materialsType{}
	for rows.Next() {
		var e materialsType
		if err := rows.Scan(&e.ID, &e.UserID, &e.ProjectID, &e.Supplier, &e.Invoice, &e.ProductCode, &e.Quantity, &e.Description, &e.UnitPrice, &e.NetPrice, &e.GST, &e.Total, &e.Date); err != nil {
			log.Println("Error scanning rows in getMaterials: ", err.Error())
			return
		}
		entries = append(entries, e)
	}
	json.NewEncoder(w).Encode(entries)
}

func getLabour(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	type labourType struct {
		ID        string  `json:"id"`
		UserID    string  `json:"user_id"`
		ProjectID string  `json:"project_id"`
		Date      string  `json:"date"`
		Employee  string  `json:"employee"`
		Type      string  `json:"type"`
		FromTime  string  `json:"from_time"`
		ToTime    string  `json:"to_time"`
		Hours     float64 `json:"hours"`
		Total     float64 `json:"total"`
		Notes     string  `json:"notes"`
	}
	rows, err := db.Query(r.Context(), "SELECT id, user_id, project_id, date::text, employee, type, from_time, to_time, hours, total, notes FROM labour WHERE user_id = $1", "ab22cf42-f2d6-401d-b3a8-5320f67bbbf5")
	if err != nil {
		log.Println("Error retrieving data from db in addLabour: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	var entries = []labourType{}
	for rows.Next() {
		var e labourType
		if err := rows.Scan(&e.ID, &e.UserID, &e.ProjectID, &e.Date, &e.Employee, &e.Type, &e.FromTime, &e.ToTime, &e.Hours, &e.Total, &e.Notes); err != nil {
			log.Println("Error scanning rows: ", err.Error())
			return
		}
		entries = append(entries, e)
	}
	json.NewEncoder(w).Encode(entries)
}

func getDispatchBoard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "PATCH, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
	}
	if err := godotenv.Load(); err != nil {
		log.Println("Error loading env in getDispatchBoard: ", err.Error())
	}
	apiKey := os.Getenv("SERVICEM8_API_KEY")
	url := "https://api.servicem8.com/api_1.0/job.json"
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Add("accept", "application/json")
	req.Header.Add("X-Api-Key", apiKey)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Print("Error initializing the default client in getDispatchBoard: ", err.Error())
	}
	defer res.Body.Close()
	type Job struct {
		UUID                     string  `json:"uuid"`
		Active                   int     `json:"active"`
		Date                     string  `json:"date"`
		JobAddress               string  `json:"job_address"`
		BillingAddress           string  `json:"billing_address"`
		Status                   string  `json:"status"`
		QuoteDate                string  `json:"quote_date"`
		WorkOrderDate            string  `json:"work_order_date"`
		InvoiceDate              string  `json:"invoice_date"`
		WorkDoneDescription      string  `json:"work_done_description"`
		GeneratedJobID           string  `json:"generated_job_id"`
		CompletionDate           string  `json:"completion_date"`
		CompletionActionedByUUID string  `json:"completion_actioned_by_uuid"`
		UnsuccessfulDate         string  `json:"unsuccessful_date"`
		PaymentDate              string  `json:"payment_date"`
		PaymentMethod            string  `json:"payment_method"`
		PaymentAmount            float64 `json:"payment_amount"`
		PaymentActionedByUUID    string  `json:"payment_actioned_by_uuid"`
		EditDate                 string  `json:"edit_date"`
		PaymentNote              string  `json:"payment_note"`
		ReadyToInvoice           string  `json:"ready_to_invoice"`
		ReadyToInvoiceStamp      string  `json:"ready_to_invoice_stamp"`
		CompanyUUID              string  `json:"company_uuid"`
		GeoIsValid               int     `json:"geo_is_valid"`
		Lng                      float64 `json:"lng"`
		Lat                      float64 `json:"lat"`
		GeoCountry               string  `json:"geo_country"`
		GeoPostcode              string  `json:"geo_postcode"`
		GeoState                 string  `json:"geo_state"`
		GeoCity                  string  `json:"geo_city"`
		GeoStreet                string  `json:"geo_street"`
		GeoNumber                string  `json:"geo_number"`
		PaymentProcessed         int     `json:"payment_processed"`
		PaymentProcessedStamp    string  `json:"payment_processed_stamp"`
		PaymentReceived          int     `json:"payment_received"`
		PaymentReceivedStamp     string  `json:"payment_received_stamp"`
		TotalInvoiceAmount       string  `json:"total_invoice_amount"`
		JobIsScheduledUntilStamp string  `json:"job_is_scheduled_until_stamp"`
		CategoryUUID             string  `json:"category_uuid"`
		QueueUUID                string  `json:"queue_uuid"`
		QueueExpiryDate          string  `json:"queue_expiry_date"`
		Badges                   string  `json:"badges"`
		QuoteSent                bool    `json:"quote_sent"`
		InvoiceSent              bool    `json:"invoice_sent"`
		PurchaseOrderNumber      string  `json:"purchase_order_number"`
		InvoiceSentStamp         string  `json:"invoice_sent_stamp"`
		QueueAssignedStaffUUID   string  `json:"queue_assigned_staff_uuid"`
		QuoteSentStamp           string  `json:"quote_sent_stamp"`
		JobDescription           string  `json:"job_description"`
		CreatedByStaffUUID       string  `json:"created_by_staff_uuid"`
	}
	var Jobs []Job
	body, _ := io.ReadAll(res.Body)
	json.Unmarshal(body, &Jobs)
	json.NewEncoder(w).Encode(Jobs)
}

func editEmployees(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "PATCH, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
	}
	id := r.PathValue("id")
	var body struct {
		NormalRate float64 `json:"normalRate"`
		OTRate     float64 `json:"otRate"`
		Payg       int     `json:"payg"`
		Super      int     `json:"super"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	_, err := db.Exec(r.Context(), "UPDATE employees SET normal_rate = $1 , ot_rate = $2, payg = $3, super = $4 WHERE id = $5", body.NormalRate, body.OTRate, body.Payg, body.Super, id)
	if err != nil {
		log.Println("Error updating table employees: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(201)
}

func uploadFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if err := godotenv.Load(); err != nil {
		log.Println("ENV failed to load in uploadFile: ", err.Error())
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		log.Println("Error grabbing the invoice file: ", err.Error())
		return
	}
	fileBody, err := io.ReadAll(file)
	if err != nil {
		log.Println("Error turning invoice file into bytes: ", err.Error())
		return
	}
	secretApiKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	headers := map[string]string{
		"apikey":        secretApiKey,
		"Authorization": "Bearer " + secretApiKey,
	}
	storageClient := storage_go.NewClient("https://ybulxbjpaxnltzhhsukn.supabase.co/storage/v1", secretApiKey, headers)
	_, err = storageClient.UploadFile("Invoices", header.Filename, bytes.NewReader(fileBody))
	if err != nil {
		log.Println("Failed to upload file in supabase: ", err.Error())
	}
	w.WriteHeader(201)
}

func extractMaterials(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if err := godotenv.Load(); err != nil {
		log.Println("ENV failed to load in extractMaterials: ", err.Error())
	}
	var body struct {
		Name string `json:"name"`
	}
	rawBody, _ := io.ReadAll(r.Body)
	json.Unmarshal(rawBody, &body)
	secretApiKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	headers := map[string]string{
		"apikey":        secretApiKey,
		"Authorization": "Bearer " + secretApiKey,
	}
	storageClient := storage_go.NewClient("https://ybulxbjpaxnltzhhsukn.supabase.co/storage/v1", secretApiKey, headers)
	result, err := storageClient.DownloadFile("Invoices", body.Name)
	if err != nil {
		log.Println("Cannot download invoice to extract it: ", err.Error())
	}
	readBody := bytes.NewReader(result)
	res, err := pdf.NewReader(readBody, readBody.Size())
	if err != nil {
		log.Println("Error reading pdf in extraction: ", err.Error())
		return
	}
	var textBuffer bytes.Buffer
	for pageNum := 1; pageNum <= res.NumPage(); pageNum++ {
		page := res.Page(pageNum)
		text, err := page.GetPlainText(nil)
		if err != nil {
			log.Println("Cannot get plain text in pdf extraction: ", err.Error())
		}
		textBuffer.WriteString(text)
	}
	newText := textBuffer.String()
	ctx := context.Background()
	var apiKey = os.Getenv("GEMINI_API_KEY")
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatal(err)
	}
	chat, err := client.Chats.Create(ctx, "gemini-3.5-flash-lite", nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	var ai_response *genai.GenerateContentResponse
	if ai_response, err = chat.SendMessage(
		ctx,
		genai.Part{
			Text: `You are an expert data extraction AI. Extract the invoice details from the provided text/image and format them into the exact JSON schema specified below.
					Do not create supplier-specific rules. Instead, semantically map the corresponding fields from the document into the target JSON keys.
					Target JSON Schema:
					{
						"supplier": "string (The company issuing the invoice, e.g., 'Reece', 'Hobs Piping', 'ALC Plumbing')",
              			"date": "string (The invoice issue date normalized to DD/MM/YYYY format)",
              			"invoice": "string (The invoice number, ID, or reference number)",
						"items": [
                			{
                  				"product_code": "string (Product code, item SKU, or 'N/A' if missing/not applicable)",
                  				"description": "string (Line item description, labor details, service rendered, or item name)",
                  				"quantity": "number (Quantity supplied or hours worked)",
                  				"ex_gst": "number (Unit price BEFORE GST or hourly rate before GST)",
                  				"gst": "number (Total GST amount for this line item. If not specified per item, calculate it as 10 percent of the item's total ex-GST value if taxable)",
                  				"total": "number (Total price for this line item including GST)"
                			}
						],
						"subtotal": "number (Sum of all items ex-GST)",
              			"gst_total": "number (Total GST for the document)",
              			"total": "number (Grand total including GST)"
					}
					Field Extraction Guidelines:
              		- Supplier: Identify the main billing entity/header. (e.g., If 'Reece Australia Pty Ltd' or 'Samios Plumbing Supplies' is at the top, capture the first word, like 'Bayon', 'Samios, 'Reece', 'ALC').
              		- Subcontractor Labor: If the invoice tracks labor hours (e.g., 'Internals 6 hours' or 'rough in at pagewood'), map 'hours' to 'quantity' and 'hourly rate' to 'ex_gst'.
              		- Non-Taxable/Reimbursements: If an item explicitly indicates it is non-taxable (e.g., parking fees, specific bills), set its 'gst' to 0.

            		Fallback Rules:
             		- Never use null or leave keys out. 
              		- For any missing text fields, use "To be determined".
              		- For any missing or unresolvable number fields, use 0.
              		- Output ONLY the raw JSON object. Do not include markdown formatting code blocks, intro text, or explanations
					---INVOICE---
					` + newText,
		},
	); err != nil {
		log.Println("Error soliciting response from Gemini in extractMaterials: ", err.Error())
		return
	}
	type materialList struct {
		ProductCode string  `json:"product_code"`
		Description string  `json:"description"`
		Quantity    float64 `json:"quantity"`
		ExGST       float64 `json:"ex_gst"`
		GST         float64 `json:"gst"`
		Total       float64 `json:"total"`
	}
	type response struct {
		Supplier string         `json:"supplier"`
		Date     string         `json:"date"`
		Invoice  string         `json:"invoice"`
		Items    []materialList `json:"items"`
		Subtotal float64        `json:"subtotal"`
		GstTotal float64        `json:"gst_total"`
		Total    float64        `json:"total"`
	}
	var message response
	stringMessage := ai_response.Text()
	err = json.Unmarshal([]byte(stringMessage), &message)
	if err != nil {
		log.Fatal("Error unmarshalling AI text in invoice extraction: ", err.Error())
	}
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(message)
	_, err = storageClient.RemoveFile("Invoices", []string{body.Name}) //at the end, remove the file once everything has been extracted
}

func clearFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if err := godotenv.Load(); err != nil {
		log.Println("Error loading env in clearFile: ", err.Error())
	}
	secretApiKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	headers := map[string]string{
		"apikey":        secretApiKey,
		"Authorization": "Bearer " + secretApiKey,
	}
	var body struct {
		Name string `json:"name"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	storageClient := storage_go.NewClient("https://ybulxbjpaxnltzhhsukn.supabase.co/storage/v1", secretApiKey, headers)
	if _, err := storageClient.RemoveFile("Invoices", []string{body.Name}); err != nil {
		log.Println("Error removing file from supabase invoices: ", err.Error())
	}
	w.WriteHeader(201)
}

func analyzeProjects(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if err := godotenv.Load(); err != nil {
		log.Println("ENV failed to load in analyzeProjects: ", err.Error())
	}
	var apiKey = os.Getenv("GEMINI_API_KEY")
	project, _, err := r.FormFile("project") //returns the filestream(project), header(metadata/information), and error
	if err != nil {
		log.Println("Error reading project file in analyzeProjects: ", err.Error())
		http.Error(w, err.Error(), 400)
	}
	file, err := io.ReadAll(project) //turn the file stream into bytes to be read by xlsx. Supabase isn't really optimal here, it doesn't need to be saved, plus even if it is we'll still do this
	if err != nil {
		log.Println("Unable to read file in analyzeProjects: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	wb, err := xlsx.OpenBinary(file) //openbinary is the only way to read bytes, other methods require reading the files/filepath
	if err != nil {
		log.Println("Unable to open project workbook in analyzeProjects: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	sh := wb.Sheets[0]
	maxRow := sh.MaxRow //provided by xlsx, self explanatory states the max rows
	maxCol := sh.MaxCol
	var values []string //declare a dynamic array
	var stringMessage string
	for row := 0; row <= maxRow; row++ {
		for col := 0; col <= maxCol; col++ {
			cell, err := sh.Cell(row, col) //provided by xlsx, loop through the col before moving up the row, required to read cells
			if err != nil {
				log.Println("Error printing out cells: ", err.Error()) //sh.cell requires handling errors, so this is here
				return
			}
			if len(strings.TrimSpace(cell.Value)) > 1 { //remove whitespace
				e := fmt.Sprintf("Row: %d Col: %d Value: %s", row, col, strings.TrimSpace(cell.Value)) //fmt sprintf builds a formatted string, %d is placeholder for int values, %s is placeholder for string values
				values = append(values, e)
			}
		}
	}
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatal(err)
	}
	chat, err := client.Chats.Create(ctx, "gemini-3.5-flash-lite", nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	prompt := fmt.Sprintf(`You are a data extraction assistant. Extract project details, contract metrics, actual costs, and profit figures from the provided coordinate-mapped spreadsheet text into a valid JSON object matching this strict schema:
	{
		"project": [
			{
				"project_name": "Unnamed Project",
				"client": "Unnamed Client",
				"address": "Unknown Address",
				"start_date": "unknown",
				"target_completion_date": "unknown",
				"job_number": "unknown",
				"contract_amount_ex_gst": 0,
				"initial_variation": 0,
				"gst": 0,
				"total_contract_price": 0,
				"materials_actual": 0,
				"materials_and_labour_variation": 0,
				"labour_subcon_charge": 0,
				"total_cost_incurred_actual": 0,
				"total_contract_price_ex_gst": 0,
				"net_profit": 0,
				"profit_margin": 0
			}
		]
	}

	Note: Extract values strictly corresponding to their labels such as "Contract Amount ex GST", "Variation Order", "Materials", "Labour / Subcon Charge", and "Net Profit". If a field is blank or missing, use the defaults shown above. Monetary and percentage fields must be JSON numbers, not quoted strings. Return only valid JSON matching this structure, with no markdown or backticks.

	Structured spreadsheet text: 
	%s`, strings.Join(values, "\n"))
	ai_response, err := chat.SendMessage(
		ctx,
		genai.Part{
			// Join the collected strings before concatenating because values is a []string.
			Text: prompt,
		},
	)
	if err != nil {
		log.Println("Error soliciting response from Gemini in analyzeProjects: ", err.Error())
		key := os.Getenv("AI_API_KEY")
		client := openai.NewClient(
			option.WithAPIKey(key),
			option.WithBaseURL("https://api.groq.com/openai/v1/"),
		)
		resp, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
			Model:           "openai/gpt-oss-20b",
			ReasoningEffort: openai.ReasoningEffortLow,
			Messages: []openai.ChatCompletionMessageParamUnion{openai.ChatCompletionMessageParamUnion{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: openai.String(prompt),
					},
				},
			}},
		})
		if err != nil {
			log.Println("Error querying OpenAI in materials.. No fallback left: ", err.Error())
			return
		}
		stringMessage = resp.Choices[0].Message.Content
	}
	stringMessage = ai_response.Text()
	type ActualCosts struct {
		Materials                   float64 `json:"materials_actual"`
		MaterialsAndLabourVariation float64 `json:"materials_and_labour_variation"`
		LabourSubconCharge          float64 `json:"labour_subcon_charge"`
		TotalCostIncurredActual     float64 `json:"total_cost_incurred_actual"`
	}
	type Project struct {
		ProjectName                 string  `json:"project_name"`
		Client                      string  `json:"client"`
		Address                     string  `json:"address"`
		StartDate                   string  `json:"start_date"`
		TargetCompletionDate        string  `json:"target_completion_date"`
		JobNumber                   string  `json:"job_number"`
		ContractAmountExGST         float64 `json:"contract_amount_ex_gst"`
		InitialVariation            float64 `json:"initial_variation"`
		GST                         float64 `json:"gst"`
		TotalContractPrice          float64 `json:"total_contract_price"`
		MaterialsActual             float64 `json:"materials_actual"`
		MaterialsAndLabourVariation float64 `json:"materials_and_labour_variation"`
		LabourSubconCharge          float64 `json:"labour_subcon_charge"`
		TotalCostIncurredActual     float64 `json:"total_cost_incurred_actual"`
		TotalContractPriceExGST     float64 `json:"total_contract_price_ex_gst"`
		NetProfit                   float64 `json:"net_profit"`
		ProfitMargin                float64 `json:"profit_margin"`
	}
	var response struct {
		Project []Project `json:"project"`
	}
	if err := json.Unmarshal([]byte(stringMessage), &response); err != nil {
		log.Println("Error decoding Gemini response in analyzeProjects: ", err.Error())
		return
	}
	json.NewEncoder(w).Encode(response)
}

type Materials struct {
	ID          string  `json:"id"`
	UserID      string  `json:"user_id"`
	ProductCode string  `json:"product_code"`
	Date        string  `json:"date"`
	Supplier    string  `json:"supplier"`
	Invoice     string  `json:"invoice"`
	Quantity    int     `json:"quantity"`
	Description string  `json:"description"`
	UnitPrice   float64 `json:"unit_price"`
	NetPrice    float64 `json:"net_price"`
	IsIncGST    bool    `json:"is_inc_gst"`
	GST         float64 `json:"gst"`
	TotalIncGST float64 `json:"total_inc_gst"`
	Markup      float64 `json:"markup"`
	IsVariation bool    `json:"isVariation"`
	Temporary   bool    `json:"temporary"`
	TemporaryID string  `json:"temporary_id"`
}
type MaterialsResponse struct {
	Materials []Materials `json:"materials"`
}

type LabourResponse struct {
	Labour []Labour `json:"labour"`
}

type Labour struct {
	Date        string  `json:"date"`
	Worker      string  `json:"worker"`
	Rate        float64 `json:"rate"`
	Hours       float64 `json:"hours"`
	Total       float64 `json:"total"`
	Type        string  `json:"type"`
	Notes       string  `json:"notes"`
	IsVariation bool    `json:"isVariation"`
}

const (
	TypeAnalyzeMaterials = "analyze:materials"
)

func analyzeMaterials(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	// id := r.PathValue("id") //this is the temporary id
	log.Println("Processing materials")
	materials, _, err := r.FormFile("materials") //returns the filestream(project), header(metadata/information), and error
	var isVariation bool
	materialType := r.FormValue("type")
	if materialType == "normal" {
		isVariation = false
	} else {
		isVariation = true
	}
	if err != nil {
		log.Println("Error reading material file in analyzeMaterials: ", err.Error())
		http.Error(w, err.Error(), 400)
	}
	file, err := io.ReadAll(materials) //turn the file stream into bytes to be read by xlsx. Supabase isn't really optimal here, it doesn't need to be saved, plus even if it is we'll still do this
	if err != nil {
		log.Println("Unable to read file in analyzeProjects: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	wb, err := xlsx.OpenBinary(file) //openbinary is the only way to read bytes, other methods require reading the files/filepath
	if err != nil {
		log.Println("Unable to open project workbook in analyzeProjects: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	sh := wb.Sheets[0]
	maxRow := sh.MaxRow //provided by xlsx, self explanatory states the max rows
	maxCol := sh.MaxCol
	var values []string //declare a dynamic array
	for row := 0; row <= maxRow; row++ {
		var selectedRow []string //reset the row every new iteration
		var finalRow string
		for col := 0; col <= maxCol; col++ {
			cell, err := sh.Cell(row, col) //provided by xlsx, loop through the col before moving up the row, required to read cells
			if err != nil {
				log.Println("Error printing out cells: ", err.Error()) //sh.cell requires handling errors, so this is here
				return
			}
			val := strings.TrimSpace(cell.Value)
			if strings.TrimSpace(val) != "" { //remove whitespace
				cell := fmt.Sprintf("Row: %d Col: %d Value: %s", row, col, val) //fmt sprintf builds a formatted string, %d is placeholder for int values, %s is placeholder for string values
				selectedRow = append(selectedRow, cell)                         //append one more time to take the row only
				finalRow = strings.Join(selectedRow, " ")
			}
		}
		values = append(values, finalRow) //the row officially moves up, but since we moved it to the row loop it appends by row, rather than by column
	}
	length := len(values)
	var responses []Materials
	tempVal := strings.Join(values, "")
	charLength := utf8.RuneCountInString(tempVal)
	increments := (length + 14) / 15
	i := 0
	var wg sync.WaitGroup
	var mu sync.Mutex
	for x := 0; x < length; x += int(increments) {
		i++                        //use to keep track, basically increments until the goroutine finishes so we know if we're on goroutine #1 or #2
		end := x + int(increments) //calculate the end so we have a basis for the chunk
		if end > length {
			end = length //if the end is greater than the length default the end to the length
		}
		chunk := values[x:end]                                                                                                                             //slice the chunk, from the x to the end
		wg.Add(1)                                                                                                                                          //add basically this is saying goroutine #1, storage is inside wg itself
		go processMaterials(strings.Join(chunk, "\n"), values[0:5], values[len(values)-5:], isVariation, i, &wg, &responses, &mu, &increments, charLength) //receive the return statement in the processMaterials, pass the pointers "&" so that we can access teh memory address directly(it points to the memory address). This is so that the moment we update the change, the change isn't lost because the copy that we passed isn't being modified, it's the memory address of the object itself.
	}

	wg.Wait() //pauses main until all workers trigger wg.done(wg becomes 0). Goroutines spawn workers concurrently in miliseconds, by the time it's reached the 15th goroutine 14/15 workers probably still aren't done. Wg.wait pauses it until it's all done
	log.Println("Done")
	for i := range responses {
		var unit_price float64
		if responses[i].IsIncGST {
			unit_price = responses[i].UnitPrice / 1.10

		} else {
			unit_price = responses[i].UnitPrice
		}
		responses[i].NetPrice = unit_price * float64(responses[i].Quantity)
		responses[i].GST = unit_price * 0.10
		responses[i].TotalIncGST = responses[i].NetPrice + responses[i].GST
	}
	json.NewEncoder(w).Encode(responses)
}

func processMaterials(text string, reference []string, endRows []string, isVariation bool, id int, wg *sync.WaitGroup, responses *[]Materials, mu *sync.Mutex, increments *int, charLength int) { //we pass responses as *[]Materials because it says "open/modify materials", the update gets thrown away if we do regular []Materials, so we use memory address via & and *
	defer wg.Done() //defer waits till everything is done before executing wg.Done, wg.Done decreases the counter until it reaches 0, which is the signal wg.Wait is waiting for to unpause
	log.Println("Goroutine: ", id)
	if err := godotenv.Load(); err != nil {
		log.Println("ENV failed to load in Extract Materials: ", err.Error())
	}
	var apiKey = os.Getenv("GEMINI_API_KEY")
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatal(err)
	}
	chat, err := client.Chats.Create(ctx, "gemini-3.5-flash-lite", nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	var message []string
	var stringMessage string
	prompt := fmt.Sprintf(
		`
		Extract materials data from a spreadsheet and return it as raw JSON.
		INPUT:
		- "Spreadsheet Cells": the line items to extract, one non-empty cell per line in the format "Row: r Col: c Value: v".
		- "Reference Rows" and "End Rows": context only. Never turn these into entries in the "materials" array.
		RULES:
		1. Use the header row in "Spreadsheet Cells" to work out which column holds each field.
		2. Output exactly one object in "materials" for every data row in "Spreadsheet Cells".
		3. Skip header rows, blank rows, and summary rows (subtotals, totals, grand totals).
		4. Read "markup" from "Reference Rows" or "End Rows". It is a single overall percentage; apply the same value to every item as a plain number (e.g. 35 or 35.99), without the percent sign.
		5. "total_inc_gst" is true if the total column header says it includes GST (e.g. "Total Inc GST"), otherwise false. Use the same value for every item.
		6. Only fill a field from the column whose header clearly matches it. Never shift, guess, or borrow values from neighbouring columns.
		7. If a field is missing, use "" for strings and 0 for numbers. Never output null and never leave out a key.
		8. Numbers must be plain JSON numbers: no currency symbols, commas, or quotes.
		OUTPUT FORMAT (return exactly this shape and nothing else):
		{"materials":[
			{
				"product_code":string
				"date":string
				"supplier":string
				"invoice":string
				"quantity":integer
				"description":string
				"unit_price:number
				"net_price":number
				"is_inc_gst":bool
				"markup":number
			}
		]}
		Do not wrap the output in Markdown code fences (no `+"```json"+`). Return raw JSON only.`+
			"Reference Rows: \n%s  \nEnd Rows: \n%s \nSpreadsheet Cells:\n%s",
		strings.Join(reference, "\n"),
		strings.Join(endRows, "\n"),
		text,
	)
	ai_response, err := chat.SendMessage(
		ctx,
		genai.Part{
			// Join the collected strings before concatenating because values is a []string.
			Text: prompt,
		},
	)
	if err != nil {
		log.Println("Error querying Gemini in processMaterials. Switching to OpenAI... :", err.Error())
		*increments = (charLength + 999) / 1000 //cus 1k chars is 250-400 tokens, then another 400 tokens for output, if we think in tokens then thats 8,000 tokens/800 tokens = 10 batches(groq's limit)
		if err := godotenv.Load(); err != nil {
			log.Println("Error loading env for OpenAI: ", err.Error())
		}
		key := os.Getenv("AI_API_KEY")
		client := openai.NewClient(
			option.WithAPIKey(key),
			option.WithBaseURL("https://api.groq.com/openai/v1/"),
		)
		resp, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
			Model:           "openai/gpt-oss-20b",
			ReasoningEffort: openai.ReasoningEffortLow,
			Messages: []openai.ChatCompletionMessageParamUnion{openai.ChatCompletionMessageParamUnion{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: openai.String(prompt),
					},
				},
			}},
		})
		if err != nil {
			log.Println("Error querying OpenAI in materials.. No fallback left: ", err.Error())
			return
		}
		message = append(message, resp.Choices[0].Message.Content)
	}
	if ai_response != nil && len(ai_response.Text()) > 0 {
		message = append(message, ai_response.Text())
	}
	stringMessage = strings.Join(message, " ")
	var response MaterialsResponse
	if err := json.Unmarshal([]byte(stringMessage), &response); err != nil {
		log.Println("Error decoding Gemini response in processMaterials: ", err.Error())
		return
	}
	materials := response.Materials
	for index := range materials {
		date, err := strconv.ParseFloat(materials[index].Date, 64) //converts a string into a float, takes the string then a second value that dictates whether float64 or float32
		if err != nil {
			log.Println("Error converting date into float in processMaterials")
		}
		convertedDate := xlsx.TimeFromExcelTime(date, false) //converts an excel time in float64 into Time.Time, xlsx advised if I don't know whether to use the 1900 or 1904 model then set the second variable to false
		newDate := convertedDate.String()
		materials[index].IsVariation = isVariation
		materials[index].Date = newDate[:10] //turn the time into string
	}
	mu.Lock()                                              //lock the mutex, this makes it so no other goroutines can touch materials at the exact time
	*responses = append(*responses, response.Materials...) // * deference is the ooperation used on a pointer to access, read, or update it
	mu.Unlock()                                            //unlock it, now the next goroutine can append
}

func analyzeLabour(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	log.Println("Processing labour")
	labour, _, err := r.FormFile("labour") //returns the filestream(project), header(metadata/information), and error
	var isVariation bool
	var increments int
	labourType := r.FormValue("variation")
	if labourType == "normal" {
		isVariation = false
	} else {
		isVariation = true
	}
	if err != nil {
		log.Println("Error reading material file in analyzeMaterials: ", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	file, err := io.ReadAll(labour) //turn the file stream into bytes to be read by xlsx. Supabase isn't really optimal here, it doesn't need to be saved, plus even if it is we'll still do this
	if err != nil {
		log.Println("Unable to read file in analyzeProjects: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	wb, err := xlsx.OpenBinary(file) //openbinary is the only way to read bytes, other methods require reading the files/filepath
	if err != nil {
		log.Println("Unable to open project workbook in analyzeProjects: ", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	sh := wb.Sheets[0]
	maxRow := sh.MaxRow //provided by xlsx, self explanatory states the max rows
	maxCol := sh.MaxCol
	var values []string //declare a dynamic array
	for row := 0; row <= maxRow; row++ {
		var selectedRow []string //reset the row every new iteration
		var finalRow string      //meant to hold the row alongside the asterisk separator
		for col := 0; col <= maxCol; col++ {
			cell, err := sh.Cell(row, col) //provided by xlsx, loop through the col before moving up the row, required to read cells
			if err != nil {
				log.Println("Error printing out cells: ", err.Error()) //sh.cell requires handling errors, so this is here
				return
			}
			val := strings.TrimSpace(cell.Value)
			if strings.TrimSpace(val) != "" { //remove whitespace
				cell := fmt.Sprintf("Row: %d Col: %d Value: %s", row, col, val) //fmt sprintf builds a formatted string, %d is placeholder for int values, %s is placeholder for string values
				selectedRow = append(selectedRow, cell)                         //append one more time to take the row only
				finalRow = strings.Join(selectedRow, " ") + "*"                 //add an asterisk to serve as the clear separator of the rows
			}
		}
		values = append(values, finalRow) //the row officially moves up, but since we moved it to the row loop it appends by row, rather than by column
	}
	length := len(values)
	tempVal := strings.Join(values, "")
	charLength := utf8.RuneCountInString(tempVal)
	var wg sync.WaitGroup  //apparently this is needed for goroutines to synchronize em
	var responses []Labour //create a dynamic array containing items of the struct fitting Response
	var mu sync.Mutex
	increments = (length + 14) / 15
	id := 0 //id variable meant to keep track of which goroutine it is
	for x := 0; x < length; x += int(increments) {
		id++                       //use to keep track, basically increments until the goroutine finishes so we know if we're on goroutine #1 or #2
		end := x + int(increments) //calculate the end so we have a basis for the chunk
		if end > length {
			end = length //if the end is greater than the length default the end to the length
		}
		chunk := values[x:end]                                                                                                                       //slice the chunk, from the x to the end                                                                                       //reduces the counter so 1 background task becomes 0                                                //space out the requests so they don't hit at the exact same timee)
		go processLabour(strings.Join(chunk, "\n"), values[0:5], values[len(values)-5:], isVariation, &wg, &responses, &mu, &increments, charLength) //receive the return statement in the processMaterials                                                     //append them in a collection of responses, spread operator to go inside the responses just like in js
		wg.Add(1)                                                                                                                                    //says "1 background task is spinning up, this is like counter = counter + 1, storage is inside the wg itself"
	}
	wg.Wait()
	json.NewEncoder(w).Encode(responses) //encode those responses to be sent to the frontend
}

func processLabour(text string, reference []string, endRows []string, isVariation bool, wg *sync.WaitGroup, responses *[]Labour, mu *sync.Mutex, increments *int, charLength int) {
	defer wg.Done()
	if err := godotenv.Load(); err != nil {
		log.Println("ENV failed to load in processLabour: ", err.Error())
	}
	var apiKey = os.Getenv("GEMINI_API_KEY")
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatal(err)
	}
	var stringMessage string
	prompt := fmt.Sprintf(
		`Extract labour data from a spreadsheet and return it as raw JSON.
		INPUT:
		- "Spreadsheet Cells": the line items to extract, one non-empty cell per line in the format "Row: r Col: c Value: v". Column numbers start from 0.
		- "Reference Rows" and "End Rows": context only. Never turn these into entries in the "labour" array.

		FIELDS:
		- date: the date the work was done
		- worker: the person or category doing the work (e.g. "Khoa", "DCP", "Angus"); the header may say "Worker" or "Category"
		- rate: cost per hour
		- hours: number of hours worked
		- total: the line total for that row
		- type: the kind of labour if a column states it (e.g. "Normal", "Overtime")
		- notes: any notes or comments for that row

		RULES:
		1. Use the header row in "Spreadsheet Cells" to work out which column holds each field.
		2. Output exactly one object in "labour" for every data row in "Spreadsheet Cells".
		3. Skip header rows, blank rows, and summary rows (subtotals, totals, grand totals).
		4. Only fill a field from the column whose header clearly matches it. Never shift, guess, or borrow values from neighbouring columns.
		5. If a field has no matching column or is empty, use "" for strings and 0 for numbers. Never output null and never leave out a key.
		6. Numbers must be plain JSON numbers: no currency symbols, commas, or quotes.
		7. "from" is from time, and "to" is to time. If these columns do not exist in the provided file, leave these values be.
		8. if "type" is left completely alone, there's no column regarding it, fill it in automatically with "Normal"
		OUTPUT FORMAT (return exactly this shape and nothing else):
		{"labour":[
				{
					"date":string,
					"worker":string,
					"rate":number,
					"hours":number,
					"total":number,
					"type":string,
					"notes":string
					"from": string
					"to": string
				}
			]
		}
		Do not wrap the output in Markdown code fences (no `+"```json"+`). Return raw JSON only.`+
			"Reference Rows: \n%s  \nEnd Rows: \n%s \nSpreadsheet Cells:\n%s",
		strings.Join(reference, "\n"),
		strings.Join(endRows, "\n"),
		text,
	)
	chat, err := client.Chats.Create(ctx, "gemini-3.5-flash-lite", nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	ai_response, err := chat.SendMessage(
		ctx,
		genai.Part{
			// Join the collected strings before concatenating because values is a []string.
			Text: prompt,
		},
	)
	if err != nil {
		log.Println("Error soliciting response from Gemini in processLabour: ", err.Error())
		return
	}
	stringMessage = ai_response.Text()
	var response LabourResponse
	if err := json.Unmarshal([]byte(stringMessage), &response); err != nil {
		log.Println("Error querying Gemini in processMaterials. Switching to OpenAI... :", err.Error())
		*increments = (charLength + 999) / 1000 //cus 1k chars is 250-400 tokens, then another 400 tokens for output, if we think in tokens then thats 8,000 tokens/800 tokens = 10 batches(groq's limit)
		if err := godotenv.Load(); err != nil {
			log.Println("Error loading env for OpenAI: ", err.Error())
		}
		key := os.Getenv("AI_API_KEY")
		client := openai.NewClient(
			option.WithAPIKey(key),
			option.WithBaseURL("https://api.groq.com/openai/v1/"),
		)
		resp, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
			Model:           "openai/gpt-oss-20b",
			ReasoningEffort: openai.ReasoningEffortLow,
			Messages: []openai.ChatCompletionMessageParamUnion{openai.ChatCompletionMessageParamUnion{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: openai.String(prompt),
					},
				},
			}},
		})
		if err != nil {
			log.Println("Error querying OpenAI in labour.. No fallback left: ", err.Error())
			return
		}
		stringMessage = resp.Choices[0].Message.Content
	}
	labourItems := response.Labour
	for index := range labourItems {
		date, err := strconv.ParseFloat(labourItems[index].Date, 64)
		if err != nil {
			log.Println("Error converting string into date in processLabour")
		}
		convertedDate := xlsx.TimeFromExcelTime(date, false)
		newDate := convertedDate.String()
		labourItems[index].IsVariation = isVariation
		labourItems[index].Date = newDate[:10]
	}
	mu.Lock()
	*responses = append(*responses, labourItems...)
	mu.Unlock()
}
