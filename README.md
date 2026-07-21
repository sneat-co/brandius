# Brandius

Brandius is the Sneat extension that owns brand and manufacturer reference
models. It was previously named Brandus; its Go implementation lives in the
[`backend/`](backend) module.

## Backend

```bash
cd backend
go build ./...
go test ./...
```

The backend is domain implementation only. Applications compose it through
ports; it does not import concrete sibling extension backends.
