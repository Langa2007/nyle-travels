.PHONY: install dev build api web
install:
	cd frontend && npm install
	cd backend && go mod tidy
api:
	cd backend && go run ./cmd/api
dev:
	@echo "Start API and frontend in separate terminals: make api, then make web"
web:
	cd frontend && npm run dev
build:
	cd backend && go build ./...
	cd frontend && npm run build
