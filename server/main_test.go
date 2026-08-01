package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestServer(t *testing.T) *server {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		t.Fatal(err)
	}
	if err := migrate(db); err != nil {
		t.Fatal(err)
	}
	return &server{db: db, password: "secret", sessions: map[string]time.Time{}}
}

func request(t *testing.T, app *server, method, path string, body any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &payload)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	app.routes().ServeHTTP(res, req)
	return res
}

func loginCookie(t *testing.T, app *server) *http.Cookie {
	t.Helper()
	res := request(t, app, http.MethodPost, "/api/login", map[string]string{"password": "secret"})
	if res.Code != http.StatusOK {
		t.Fatalf("login status = %d", res.Code)
	}
	cookies := res.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("login did not set a cookie")
	}
	return cookies[0]
}

func decodeBody[T any](t *testing.T, res *httptest.ResponseRecorder) T {
	t.Helper()
	var body T
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestAuthRequired(t *testing.T) {
	app := newTestServer(t)
	res := request(t, app, http.MethodGet, "/api/departments", nil)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
}

func TestDepartmentAndAssetCRUDRules(t *testing.T) {
	app := newTestServer(t)
	cookie := loginCookie(t, app)

	deptRes := request(t, app, http.MethodPost, "/api/departments", department{
		Nome:        "TI",
		Codigo:      "TI",
		Responsavel: "Maria",
	}, cookie)
	if deptRes.Code != http.StatusCreated {
		t.Fatalf("department status = %d, body = %s", deptRes.Code, deptRes.Body.String())
	}
	dept := decodeBody[department](t, deptRes)
	if dept.ID == "" {
		t.Fatal("department id is empty")
	}

	duplicateDept := request(t, app, http.MethodPost, "/api/departments", department{
		Nome:        "Tecnologia",
		Codigo:      "TI",
		Responsavel: "Joao",
	}, cookie)
	if duplicateDept.Code != http.StatusConflict {
		t.Fatalf("duplicate department status = %d, want %d", duplicateDept.Code, http.StatusConflict)
	}

	assetRes := request(t, app, http.MethodPost, "/api/assets", asset{
		Patrimonio:   "0099",
		Nome:         "Notebook Dell",
		DepartmentID: dept.ID,
		Estado:       "Regular",
	}, cookie)
	if assetRes.Code != http.StatusCreated {
		t.Fatalf("asset status = %d, body = %s", assetRes.Code, assetRes.Body.String())
	}
	savedAsset := decodeBody[asset](t, assetRes)
	if savedAsset.ID == "" || savedAsset.Setor != "TI" {
		t.Fatalf("unexpected asset response: %+v", savedAsset)
	}

	duplicateAsset := request(t, app, http.MethodPost, "/api/assets", asset{
		Patrimonio:   "0099",
		Nome:         "Desktop",
		DepartmentID: dept.ID,
		Estado:       "Bom",
	}, cookie)
	if duplicateAsset.Code != http.StatusConflict {
		t.Fatalf("duplicate asset status = %d, want %d", duplicateAsset.Code, http.StatusConflict)
	}

	deleteDept := request(t, app, http.MethodDelete, "/api/departments/"+dept.ID, nil, cookie)
	if deleteDept.Code != http.StatusConflict {
		t.Fatalf("delete department status = %d, want %d", deleteDept.Code, http.StatusConflict)
	}

	deleteAsset := request(t, app, http.MethodDelete, "/api/assets/"+savedAsset.ID, nil, cookie)
	if deleteAsset.Code != http.StatusNoContent {
		t.Fatalf("delete asset status = %d, want %d", deleteAsset.Code, http.StatusNoContent)
	}

	deleteDept = request(t, app, http.MethodDelete, "/api/departments/"+dept.ID, nil, cookie)
	if deleteDept.Code != http.StatusNoContent {
		t.Fatalf("delete department after asset removal status = %d, want %d", deleteDept.Code, http.StatusNoContent)
	}
}
