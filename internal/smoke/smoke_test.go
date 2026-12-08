//go:build smoke

// Package smoke is an end-to-end check run against a live server and a seeded
// database. It is excluded from normal builds/tests by the "smoke" build tag.
//
//	podman run --rm --network=host ... go test -tags smoke ./internal/smoke -v
package smoke

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

const base = "http://localhost:8080/api/v1"

func request(t *testing.T, method, path, token string, body any) (int, map[string]any) {
	return doRequest(t, method, path, token, body, nil)
}

func requestKey(t *testing.T, method, path, token, key string, body any) (int, map[string]any) {
	return doRequest(t, method, path, token, body, map[string]string{"Idempotency-Key": key})
}

func doRequest(t *testing.T, method, path, token string, body any, headers map[string]string) (int, map[string]any) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, base+path, r)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

func login(t *testing.T, email string) string {
	t.Helper()
	status, body := request(t, "POST", "/auth/login", "", map[string]string{
		"email": email, "password": "password123",
	})
	if status != 200 {
		t.Fatalf("login %s: status %d body %v", email, status, body)
	}
	data, _ := body["data"].(map[string]any)
	tok, _ := data["token"].(string)
	if tok == "" {
		t.Fatalf("login %s: empty token", email)
	}
	return tok
}

func TestEndToEnd(t *testing.T) {
	admin := login(t, "bimbim@coffeeshop.id")
	cashier := login(t, "budi@coffeeshop.id")

	// AC-2: wrong password is rejected by Keycloak via the proxy.
	if status, _ := request(t, "POST", "/auth/login", "", map[string]string{
		"email": "bimbim@coffeeshop.id", "password": "wrong-password",
	}); status != 401 {
		t.Fatalf("wrong password: status %d, want 401", status)
	}

	// AC-3: cashier cannot write the catalog (admin-only).
	if status, _ := request(t, "POST", "/products", cashier, map[string]any{}); status != 403 {
		t.Fatalf("cashier product create: status %d, want 403", status)
	}

	// AC-5: a staff token is not a customer table session.
	if status, _ := request(t, "GET", "/customer/menu", admin, nil); status != 401 {
		t.Fatalf("staff token on customer route: status %d, want 401", status)
	}

	// Auth boundary.
	if status, _ := request(t, "GET", "/orders", "", nil); status != 401 {
		t.Fatalf("orders without token: status %d, want 401", status)
	}
	if status, _ := request(t, "GET", "/orders", admin, nil); status != 200 {
		t.Fatalf("orders with admin token: status %d, want 200", status)
	}

	// FR-7.3: every response carries the request id.
	{
		req, _ := http.NewRequest("GET", base+"/orders", nil)
		req.Header.Set("Authorization", "Bearer "+admin)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request-id check: %v", err)
		}
		defer resp.Body.Close()
		if resp.Header.Get("X-Request-ID") == "" {
			t.Fatal("missing X-Request-ID response header")
		}
	}

	// FR-7.4: health reflects DB and cache.
	{
		resp, err := http.Get("http://localhost:8080/health")
		if err != nil {
			t.Fatalf("health: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("health: status %d, want 200", resp.StatusCode)
		}
	}

	// FR-7.1: order list supports filters + pagination.
	{
		status, list := request(t, "GET", "/orders?status=pending&per_page=5", admin, nil)
		if status != 200 {
			t.Fatalf("order list: status %d body %v", status, list)
		}
		data, _ := list["data"].(map[string]any)
		if data == nil {
			t.Fatalf("order list: data missing: %v", list)
		}
		if _, ok := data["items"].([]any); !ok {
			t.Fatalf("order list: items missing: %v", data)
		}
		if _, ok := data["meta"].(map[string]any); !ok {
			t.Fatalf("order list: meta missing: %v", data)
		}
	}

	// Get an active table's QR token via the admin endpoint.
	_, tables := request(t, "GET", "/tables", admin, nil)
	data, _ := tables["data"].(map[string]any)
	items, _ := data["items"].([]any)
	if len(items) == 0 {
		t.Fatal("no tables returned by seed")
	}
	qr, _ := items[0].(map[string]any)["qr_token"].(string)
	if qr == "" {
		t.Fatal("table has empty qr_token")
	}

	// Exchange QR for a customer session.
	status, sess := request(t, "POST", "/qr/"+qr+"/session", "", nil)
	if status != 200 {
		t.Fatalf("qr session: status %d body %v", status, sess)
	}
	sessData, _ := sess["data"].(map[string]any)
	sessionToken, _ := sessData["session_token"].(string)
	if sessionToken == "" {
		t.Fatal("empty session token")
	}

	// Menu must be readable with the table session.
	status, menu := request(t, "GET", "/customer/menu", sessionToken, nil)
	if status != 200 {
		t.Fatalf("menu: status %d", status)
	}
	products := sliceOf(menu["data"])
	if len(products) == 0 {
		t.Fatal("menu returned no products")
	}

	var pid, aid int64
	for _, p := range products {
		pm, _ := p.(map[string]any)
		id := int64(pm["id"].(float64))
		if addons, ok := pm["addons"].([]any); ok && len(addons) > 0 {
			pid = id
			aid = int64(addons[0].(map[string]any)["id"].(float64))
			break
		}
	}
	if pid == 0 {
		// Fall back to a product with no add-on.
		pm := products[0].(map[string]any)
		pid = int64(pm["id"].(float64))
	}

	orderBody := map[string]any{
		"customer_name":  "Smoke Test",
		"customer_email": "smoke@example.com",
		"payment_method": "cash",
		"items": []map[string]any{{
			"product_id": pid,
			"quantity":   1,
			"addon_ids":  addonIDs(aid),
		}},
	}

	// Place the order (cash).
	key := fmt.Sprintf("smoke-%d", time.Now().UnixNano())
	status, o1 := requestKey(t, "POST", "/customer/orders", sessionToken, key, orderBody)
	if status != 201 {
		t.Fatalf("create order: status %d body %v", status, o1)
	}
	orderID := int64(o1["data"].(map[string]any)["id"].(float64))

	// Idempotency: the same key returns the same order.
	status, o2 := requestKey(t, "POST", "/customer/orders", sessionToken, key, orderBody)
	if status != 201 {
		t.Fatalf("retry order: status %d", status)
	}
	if got := int64(o2["data"].(map[string]any)["id"].(float64)); got != orderID {
		t.Fatalf("idempotency broken: first=%d retry=%d", orderID, got)
	}

	// Cashier settles cash.
	path := fmt.Sprintf("/orders/%d/settle-cash", orderID)
	if status, body := request(t, "POST", path, cashier, nil); status != 200 {
		t.Fatalf("settle cash: status %d body %v", status, body)
	}

	// Order is confirmed after settlement.
	status, got := request(t, "GET", fmt.Sprintf("/orders/%d", orderID), cashier, nil)
	if status != 200 {
		t.Fatalf("read order: status %d", status)
	}
	order := got["data"].(map[string]any)
	if order["status"] != "confirmed" {
		t.Fatalf("order status = %v, want confirmed", order["status"])
	}
	t.Logf("cash order %v status=%v items=%d", order["order_number"], order["status"], len(sliceOf(order["items"])))

	// Online payment: webhook must transition exactly once (AC-5).
	onlineBody := map[string]any{
		"customer_name":  "Smoke Online",
		"customer_email": "smoke-online@example.com",
		"payment_method": "qris",
		"items": []map[string]any{{
			"product_id": pid,
			"quantity":   1,
			"addon_ids":  addonIDs(aid),
		}},
	}
	status, o3 := requestKey(t, "POST", "/customer/orders", sessionToken,
		fmt.Sprintf("smoke-qris-%d", time.Now().UnixNano()), onlineBody)
	if status != 201 {
		t.Fatalf("create online order: status %d body %v", status, o3)
	}
	onlineID := int64(o3["data"].(map[string]any)["id"].(float64))

	// FR-5.2: obtain the gateway instruction through the API.
	status, charge := request(t, "POST", fmt.Sprintf("/customer/orders/%d/charge", onlineID), sessionToken, nil)
	if status != 200 {
		t.Fatalf("charge: status %d body %v", status, charge)
	}
	inst, _ := charge["data"].(map[string]any)
	ref, _ := inst["payment_ref"].(string)
	amount, _ := inst["amount"].(float64)
	if ref == "" || amount <= 0 {
		t.Fatalf("charge instruction missing payment_ref/amount: %v", inst)
	}
	notice := map[string]any{"payment_ref": ref, "status": "paid", "amount": amount}

	status, body := request(t, "POST", "/dev/simulate-payment", "", notice)
	if status == 404 {
		t.Log("fake gateway not enabled (PAYMENT_PROVIDER != fake); skipping webhook check")
		return
	}
	if status != 200 {
		t.Fatalf("simulate webhook: status %d body %v", status, body)
	}
	// A duplicate delivery must not change anything.
	if status, body := request(t, "POST", "/dev/simulate-payment", "", notice); status != 200 {
		t.Fatalf("duplicate webhook: status %d body %v", status, body)
	}
	_, od := request(t, "GET", fmt.Sprintf("/orders/%d", onlineID), cashier, nil)
	if got := od["data"].(map[string]any)["status"]; got != "confirmed" {
		t.Fatalf("online order status = %v, want confirmed", got)
	}
	t.Logf("online order %d confirmed after duplicate webhook", onlineID)
}

func sliceOf(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	if m, ok := v.(map[string]any); ok {
		if s, ok := m["items"].([]any); ok {
			return s
		}
	}
	return nil
}

func addonIDs(id int64) []int64 {
	if id == 0 {
		return nil
	}
	return []int64{id}
}
