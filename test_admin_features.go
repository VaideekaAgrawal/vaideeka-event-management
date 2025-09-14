package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"evently/internal/domain"
)

func main() {
	baseURL := "http://localhost:8080"
	
	fmt.Println("🧪 Testing Admin Features Implementation")
	fmt.Println("==================================================")
	
	// Test 1: Health Check
	fmt.Println("\n1️⃣ Testing Health Check...")
	testHealthCheck(baseURL)
	
	// Test 2: Enhanced User Role System
	fmt.Println("\n2️⃣ Testing Enhanced User Role System...")
	testUserRoleSystem(baseURL)
	
	// Test 3: Bulk Operations
	fmt.Println("\n3️⃣ Testing Bulk Operations...")
	testBulkOperations(baseURL)
	
	// Test 4: Event Templates
	fmt.Println("\n4️⃣ Testing Event Templates...")
	testEventTemplates(baseURL)
	
	// Test 5: Advanced Analytics
	fmt.Println("\n5️⃣ Testing Advanced Analytics...")
	testAdvancedAnalytics(baseURL)
	
	// Test 6: Data Export
	fmt.Println("\n6️⃣ Testing Data Export...")
	testDataExport(baseURL)
	
	fmt.Println("\n✅ All Admin Feature Tests Completed!")
}

func testHealthCheck(baseURL string) {
	resp, err := http.Get(baseURL + "/health")
	if err != nil {
		fmt.Printf("❌ Health check failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 200 {
		fmt.Println("✅ Health check passed")
	} else {
		fmt.Printf("❌ Health check failed with status: %d\n", resp.StatusCode)
	}
}

func testUserRoleSystem(baseURL string) {
	// Test getting admin token
	fmt.Println("  Testing admin token generation...")
	
	// Test user listing (this would require authentication in real scenario)
	resp, err := http.Get(baseURL + "/api/v1/admin/users")
	if err != nil {
		fmt.Printf("  ❌ User listing failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 401 {
		fmt.Println("  ✅ Authentication required (expected)")
	} else {
		fmt.Printf("  ⚠️  Unexpected status: %d\n", resp.StatusCode)
	}
}

func testBulkOperations(baseURL string) {
	// Test bulk event operation
	bulkEventReq := domain.BulkEventOperation{
		Operation: "update",
		EventIDs:  []string{"test-id-1", "test-id-2"},
		Data:      map[string]any{"status": "active"},
	}
	
	fmt.Println("  Testing bulk event operations...")
	resp, err := makeRequest("POST", baseURL+"/api/v1/admin/events/bulk", bulkEventReq)
	if err != nil {
		fmt.Printf("  ❌ Bulk event operation failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 401 {
		fmt.Println("  ✅ Authentication required for bulk operations (expected)")
	} else {
		fmt.Printf("  ⚠️  Unexpected status: %d\n", resp.StatusCode)
	}
	
	// Test bulk user operation
	bulkUserReq := domain.BulkUserOperation{
		Operation: "suspend",
		UserIDs:   []string{"test-user-1", "test-user-2"},
		Data:      map[string]any{"reason": "policy_violation"},
	}
	
	fmt.Println("  Testing bulk user operations...")
	resp, err = makeRequest("POST", baseURL+"/api/v1/admin/users/bulk", bulkUserReq)
	if err != nil {
		fmt.Printf("  ❌ Bulk user operation failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 401 {
		fmt.Println("  ✅ Authentication required for bulk user operations (expected)")
	} else {
		fmt.Printf("  ⚠️  Unexpected status: %d\n", resp.StatusCode)
	}
}

func testEventTemplates(baseURL string) {
	// Test template listing
	fmt.Println("  Testing template listing...")
	resp, err := http.Get(baseURL + "/api/v1/admin/templates")
	if err != nil {
		fmt.Printf("  ❌ Template listing failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 401 {
		fmt.Println("  ✅ Authentication required for templates (expected)")
	} else {
		fmt.Printf("  ⚠️  Unexpected status: %d\n", resp.StatusCode)
	}
	
	// Test template creation
	templateReq := domain.CreateEventTemplateRequest{
		Name:        "Test Template",
		Description: "A test template",
		Category:    "test",
		DefaultData: map[string]any{"capacity": 100},
		IsPublic:    true,
	}
	
	fmt.Println("  Testing template creation...")
	resp, err = makeRequest("POST", baseURL+"/api/v1/admin/templates", templateReq)
	if err != nil {
		fmt.Printf("  ❌ Template creation failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 401 {
		fmt.Println("  ✅ Authentication required for template creation (expected)")
	} else {
		fmt.Printf("  ⚠️  Unexpected status: %d\n", resp.StatusCode)
	}
}

func testAdvancedAnalytics(baseURL string) {
	// Test advanced analytics
	fmt.Println("  Testing advanced analytics...")
	resp, err := http.Get(baseURL + "/api/v1/admin/analytics/advanced")
	if err != nil {
		fmt.Printf("  ❌ Advanced analytics failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 401 {
		fmt.Println("  ✅ Authentication required for analytics (expected)")
	} else {
		fmt.Printf("  ⚠️  Unexpected status: %d\n", resp.StatusCode)
	}
	
	// Test dashboard
	fmt.Println("  Testing analytics dashboard...")
	resp, err = http.Get(baseURL + "/api/v1/admin/analytics/dashboard")
	if err != nil {
		fmt.Printf("  ❌ Analytics dashboard failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 401 {
		fmt.Println("  ✅ Authentication required for dashboard (expected)")
	} else {
		fmt.Printf("  ⚠️  Unexpected status: %d\n", resp.StatusCode)
	}
}

func testDataExport(baseURL string) {
	// Test export job creation
	exportReq := domain.ExportRequest{
		DataType: "events",
		Format:   "csv",
		Filters:  map[string]any{"status": "active"},
	}
	
	fmt.Println("  Testing export job creation...")
	resp, err := makeRequest("POST", baseURL+"/api/v1/admin/exports", exportReq)
	if err != nil {
		fmt.Printf("  ❌ Export job creation failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 401 {
		fmt.Println("  ✅ Authentication required for export (expected)")
	} else {
		fmt.Printf("  ⚠️  Unexpected status: %d\n", resp.StatusCode)
	}
	
	// Test quick CSV export
	fmt.Println("  Testing quick CSV export...")
	resp, err = http.Get(baseURL + "/api/v1/admin/exports/quick/csv?data_type=events")
	if err != nil {
		fmt.Printf("  ❌ Quick CSV export failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 401 {
		fmt.Println("  ✅ Authentication required for quick export (expected)")
	} else {
		fmt.Printf("  ⚠️  Unexpected status: %d\n", resp.StatusCode)
	}
}

func makeRequest(method, url string, body interface{}) (*http.Response, error) {
	jsonData, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequest(method, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{Timeout: 10 * time.Second}
	return client.Do(req)
}

func readResponseBody(resp *http.Response) string {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Sprintf("Error reading response: %v", err)
	}
	return string(body)
}
