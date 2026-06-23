# Future Improvements

## Auth (login / register)
Disabled for now. All auth code is still present in:
- `handlers/auth.go`
- `services/user.go`
- `db/postgres.go`
- `models/user.go`
- `templates/login.html`, `templates/register.html`

### To re-enable:
1. Uncomment `handlers.InitDB` and routes in `main.go`
2. Re-enable the `db` service in `docker-compose.yml`
3. Generate bcrypt password hash for your account
4. Insert user into the `users` table
