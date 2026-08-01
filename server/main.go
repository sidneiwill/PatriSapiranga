package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

type server struct {
	db       *sql.DB
	password string
	mu       sync.Mutex
	sessions map[string]time.Time
}

type department struct {
	ID          string `json:"id"`
	Nome        string `json:"nome"`
	Codigo      string `json:"codigo"`
	Responsavel string `json:"responsavel"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type asset struct {
	ID           string `json:"id"`
	Patrimonio   string `json:"patrimonio"`
	Nome         string `json:"nome"`
	Setor        string `json:"setor"`
	DepartmentID string `json:"department_id"`
	Estado       string `json:"estado"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type apiError struct {
	Error string `json:"error"`
}

func main() {
	dbPath := env("PATRI_DB_PATH", "./data/patrisapiranga.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatal(err)
	}

	db, err := openDB(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := &server{
		db:       db,
		password: env("PATRI_ADMIN_PASSWORD", "admin"),
		sessions: map[string]time.Time{},
	}

	addr := env("PATRI_ADDR", ":8080")
	log.Printf("PatriSapiranga API listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, app.routes()))
}

func env(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func migrate(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS departments (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	code TEXT NOT NULL UNIQUE,
	manager TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS assets (
	id TEXT PRIMARY KEY,
	patrimony_code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	department_id TEXT NOT NULL,
	condition TEXT NOT NULL CHECK (condition IN ('Bom', 'Regular', 'Ruim')),
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	FOREIGN KEY (department_id) REFERENCES departments(id) ON UPDATE CASCADE ON DELETE RESTRICT
);
`)
	return err
}

func (s *server) routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Post("/api/login", s.login)

	r.Group(func(r chi.Router) {
		r.Use(s.requireSession)
		r.Get("/api/session", func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
		})
		r.Get("/api/departments", s.listDepartments)
		r.Post("/api/departments", s.createDepartment)
		r.Put("/api/departments/{id}", s.updateDepartment)
		r.Delete("/api/departments/{id}", s.deleteDepartment)
		r.Get("/api/assets", s.listAssets)
		r.Post("/api/assets", s.createAsset)
		r.Put("/api/assets/{id}", s.updateAsset)
		r.Delete("/api/assets/{id}", s.deleteAsset)
	})

	return r
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Dados de login invalidos.")
		return
	}
	if body.Password != s.password {
		writeError(w, http.StatusUnauthorized, "Senha invalida.")
		return
	}

	token, err := randomToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Nao foi possivel iniciar sessao.")
		return
	}
	expires := time.Now().Add(12 * time.Hour)
	s.mu.Lock()
	s.sessions[token] = expires
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{
		Name:     "patri_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
}

func (s *server) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("patri_session")
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Sessao obrigatoria.")
			return
		}
		s.mu.Lock()
		expires, ok := s.sessions[cookie.Value]
		if !ok || time.Now().After(expires) {
			delete(s.sessions, cookie.Value)
			s.mu.Unlock()
			writeError(w, http.StatusUnauthorized, "Sessao expirada.")
			return
		}
		s.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}

func randomToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	sum := sha256.Sum256(bytes)
	return hex.EncodeToString(sum[:]), nil
}

func (s *server) listDepartments(w http.ResponseWriter, _ *http.Request) {
	rows, err := s.db.Query(`SELECT id, name, code, manager, created_at, updated_at FROM departments ORDER BY name`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Nao foi possivel carregar setores.")
		return
	}
	defer rows.Close()

	items := []department{}
	for rows.Next() {
		var item department
		if err := rows.Scan(&item.ID, &item.Nome, &item.Codigo, &item.Responsavel, &item.CreatedAt, &item.UpdatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "Nao foi possivel carregar setores.")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) createDepartment(w http.ResponseWriter, r *http.Request) {
	var input department
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Dados do setor invalidos.")
		return
	}
	item, err := normalizeDepartment(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item.ID = uuid.NewString()
	now := nowText()
	item.CreatedAt = now
	item.UpdatedAt = now

	_, err = s.db.Exec(`INSERT INTO departments (id, name, code, manager, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		item.ID, item.Nome, item.Codigo, item.Responsavel, item.CreatedAt, item.UpdatedAt)
	if isUnique(err) {
		writeError(w, http.StatusConflict, "Ja existe um setor com este codigo.")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Nao foi possivel salvar o setor.")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *server) updateDepartment(w http.ResponseWriter, r *http.Request) {
	var input department
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Dados do setor invalidos.")
		return
	}
	item, err := normalizeDepartment(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item.ID = chi.URLParam(r, "id")
	item.UpdatedAt = nowText()

	result, err := s.db.Exec(`UPDATE departments SET name = ?, code = ?, manager = ?, updated_at = ? WHERE id = ?`,
		item.Nome, item.Codigo, item.Responsavel, item.UpdatedAt, item.ID)
	if isUnique(err) {
		writeError(w, http.StatusConflict, "Ja existe um setor com este codigo.")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Nao foi possivel atualizar o setor.")
		return
	}
	if changed, _ := result.RowsAffected(); changed == 0 {
		writeError(w, http.StatusNotFound, "Setor nao encontrado.")
		return
	}
	s.getDepartment(w, item.ID)
}

func (s *server) getDepartment(w http.ResponseWriter, id string) {
	var item department
	err := s.db.QueryRow(`SELECT id, name, code, manager, created_at, updated_at FROM departments WHERE id = ?`, id).
		Scan(&item.ID, &item.Nome, &item.Codigo, &item.Responsavel, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "Setor nao encontrado.")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *server) deleteDepartment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM assets WHERE department_id = ?`, id).Scan(&count); err != nil {
		writeError(w, http.StatusInternalServerError, "Nao foi possivel validar o setor.")
		return
	}
	if count > 0 {
		writeError(w, http.StatusConflict, "Este setor possui bens vinculados. Mova ou edite os bens antes de excluir.")
		return
	}
	result, err := s.db.Exec(`DELETE FROM departments WHERE id = ?`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Nao foi possivel excluir o setor.")
		return
	}
	if changed, _ := result.RowsAffected(); changed == 0 {
		writeError(w, http.StatusNotFound, "Setor nao encontrado.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) listAssets(w http.ResponseWriter, _ *http.Request) {
	rows, err := s.db.Query(`
SELECT assets.id, assets.patrimony_code, assets.name, departments.name, assets.department_id, assets.condition, assets.created_at, assets.updated_at
FROM assets
JOIN departments ON departments.id = assets.department_id
ORDER BY assets.created_at DESC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Nao foi possivel carregar bens.")
		return
	}
	defer rows.Close()

	items := []asset{}
	for rows.Next() {
		var item asset
		if err := rows.Scan(&item.ID, &item.Patrimonio, &item.Nome, &item.Setor, &item.DepartmentID, &item.Estado, &item.CreatedAt, &item.UpdatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "Nao foi possivel carregar bens.")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *server) createAsset(w http.ResponseWriter, r *http.Request) {
	var input asset
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Dados do bem invalidos.")
		return
	}
	item, err := normalizeAsset(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !s.departmentExists(item.DepartmentID) {
		writeError(w, http.StatusBadRequest, "Setor informado nao existe.")
		return
	}
	item.ID = uuid.NewString()
	now := nowText()
	item.CreatedAt = now
	item.UpdatedAt = now

	_, err = s.db.Exec(`INSERT INTO assets (id, patrimony_code, name, department_id, condition, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.Patrimonio, item.Nome, item.DepartmentID, item.Estado, item.CreatedAt, item.UpdatedAt)
	if isUnique(err) {
		writeError(w, http.StatusConflict, "Ja existe um bem com este patrimonio.")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Nao foi possivel salvar o bem.")
		return
	}
	s.getAsset(w, item.ID, http.StatusCreated)
}

func (s *server) updateAsset(w http.ResponseWriter, r *http.Request) {
	var input asset
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Dados do bem invalidos.")
		return
	}
	item, err := normalizeAsset(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	item.ID = chi.URLParam(r, "id")
	if !s.departmentExists(item.DepartmentID) {
		writeError(w, http.StatusBadRequest, "Setor informado nao existe.")
		return
	}
	item.UpdatedAt = nowText()

	result, err := s.db.Exec(`UPDATE assets SET patrimony_code = ?, name = ?, department_id = ?, condition = ?, updated_at = ? WHERE id = ?`,
		item.Patrimonio, item.Nome, item.DepartmentID, item.Estado, item.UpdatedAt, item.ID)
	if isUnique(err) {
		writeError(w, http.StatusConflict, "Ja existe um bem com este patrimonio.")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Nao foi possivel atualizar o bem.")
		return
	}
	if changed, _ := result.RowsAffected(); changed == 0 {
		writeError(w, http.StatusNotFound, "Bem nao encontrado.")
		return
	}
	s.getAsset(w, item.ID, http.StatusOK)
}

func (s *server) getAsset(w http.ResponseWriter, id string, status int) {
	var item asset
	err := s.db.QueryRow(`
SELECT assets.id, assets.patrimony_code, assets.name, departments.name, assets.department_id, assets.condition, assets.created_at, assets.updated_at
FROM assets
JOIN departments ON departments.id = assets.department_id
WHERE assets.id = ?`, id).
		Scan(&item.ID, &item.Patrimonio, &item.Nome, &item.Setor, &item.DepartmentID, &item.Estado, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "Bem nao encontrado.")
		return
	}
	writeJSON(w, status, item)
}

func (s *server) deleteAsset(w http.ResponseWriter, r *http.Request) {
	result, err := s.db.Exec(`DELETE FROM assets WHERE id = ?`, chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Nao foi possivel excluir o bem.")
		return
	}
	if changed, _ := result.RowsAffected(); changed == 0 {
		writeError(w, http.StatusNotFound, "Bem nao encontrado.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func normalizeDepartment(input department) (department, error) {
	item := department{
		Nome:        strings.TrimSpace(input.Nome),
		Codigo:      strings.TrimSpace(input.Codigo),
		Responsavel: strings.TrimSpace(input.Responsavel),
	}
	if item.Nome == "" {
		return item, errors.New("Nome do setor e obrigatorio.")
	}
	if item.Codigo == "" {
		return item, errors.New("Codigo do setor e obrigatorio.")
	}
	if item.Responsavel == "" {
		return item, errors.New("Responsavel do setor e obrigatorio.")
	}
	return item, nil
}

func normalizeAsset(input asset) (asset, error) {
	item := asset{
		Patrimonio:   strings.TrimSpace(input.Patrimonio),
		Nome:         strings.TrimSpace(input.Nome),
		DepartmentID: strings.TrimSpace(input.DepartmentID),
		Estado:       strings.TrimSpace(input.Estado),
	}
	if item.Patrimonio == "" {
		return item, errors.New("Patrimonio e obrigatorio.")
	}
	if item.Nome == "" {
		return item, errors.New("Descricao do bem e obrigatoria.")
	}
	if item.DepartmentID == "" {
		return item, errors.New("Setor do bem e obrigatorio.")
	}
	if item.Estado != "Bom" && item.Estado != "Regular" && item.Estado != "Ruim" {
		return item, errors.New("Estado do bem invalido.")
	}
	return item, nil
}

func (s *server) departmentExists(id string) bool {
	var exists int
	err := s.db.QueryRow(`SELECT 1 FROM departments WHERE id = ?`, id).Scan(&exists)
	return err == nil
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "constraint failed")
}

func nowText() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, apiError{Error: message})
}
