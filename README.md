# GoFood Takeout

GoFood Takeout is a full-stack online food ordering system. It includes a Go backend, an admin dashboard, a mobile web client, and a UniApp mini program client.

## Features

- Email verification code login for users
- Menu browsing, dish and set meal ordering
- Shopping cart, address book, and order history
- Admin employee login and permission-protected APIs
- Category, dish, set meal, and order management
- Shop status control, order reminders, and WebSocket notifications
- Business dashboard and statistics reports

## Tech Stack

- Backend: Go, Gin, Gorm, MySQL, Redis, JWT, Swagger
- Admin: Vue 2, TypeScript, Element UI
- Web client: Vue 2, Vue Router, Vuex, Element UI
- Mini program: UniApp

## Project Structure

```text
.
├── admin/      # Admin dashboard
├── deploy/     # Database scripts and seed data
├── miniapp/    # UniApp mini program client
├── server/     # Go backend API service
└── web/        # Mobile web client
```

## Quick Start

1. Install Go, Node.js, MySQL, and Redis.
2. Create the database and tables:

   ```bash
   mysql -u root -p < deploy/mysql.sql
   ```

3. Update backend configuration in `server/config.yaml`.
4. Start the backend:

   ```bash
   cd server
   go run ./cmd
   ```

5. Start the admin dashboard:

   ```bash
   cd admin
   npm install
   npm run serve
   ```

6. Start the web client:

   ```bash
   cd web
   npm install
   npm run serve
   ```

## Notes

- Default backend port: `8080`
- Swagger docs: `http://localhost:8080/swagger/index.html`
- Replace all placeholder credentials in `server/config.yaml` before running email, OSS, Redis, or production database features.
