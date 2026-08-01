# PatriSapiranga

PatriSapiranga is a patrimonial control app for managing setores and bens. The frontend is Vue 3 + Vite. The backend is a Go REST API with SQLite.

## Requirements

- Node.js `^20.19.0` or `>=22.12.0`
- npm
- Go `1.26+`

## Install

```sh
npm install

cd server
go mod download
cd ..
```

## Run Locally

Start the Go API in one terminal:

```sh
cd server
PATRI_DB_PATH=./data/patrisapiranga.db PATRI_ADMIN_PASSWORD=admin go run .
```

Start the Vue frontend in another terminal:

```sh
npm run dev
```

Open the Vite URL shown in the terminal. The frontend proxies `/api` to `http://localhost:8080`.

Default local login:

```txt
Senha: admin
```

Set `PATRI_ADMIN_PASSWORD` before any real/internal use. Do not rely on the fallback password.

## Backend Configuration

Environment variables:

```txt
PATRI_DB_PATH              SQLite database path. Default: ./data/patrisapiranga.db
PATRI_ADMIN_PASSWORD       Admin login password. Default: admin
PATRI_ADDR                 API bind address. Default: :8080
```

For a future home-server deployment, use a server-managed database path, for example:

```sh
PATRI_DB_PATH=/var/lib/patrisapiranga/patrisapiranga.db PATRI_ADMIN_PASSWORD='change-me' ./server
```

## Data Model

The backend currently manages:

- `departments`: setores with UUID text IDs, unique code, name, and manager.
- `assets`: bens with UUID text IDs, unique required patrimony code, description, condition, and `department_id`.

Department deletion is blocked when assets still reference the department.

## Useful Commands

Frontend:

```sh
npm run format
npm run test:unit -- --run
npm run build
npm run lint
```

Backend:

```sh
cd server
gofmt -w main.go main_test.go
go test ./...
```

Full local verification used for this project:

```sh
npm run format
npm run test:unit -- --run
npm run build
git diff --check

cd server
gofmt -w main.go main_test.go
go test ./...
```

## Notes

- The app no longer uses `localStorage` for setores or bens.
- The backend confirms create/edit/delete operations before the UI updates.
- CSV import/export is intentionally not implemented yet.
- Inventory sessions are planned next, after the backend foundation.
