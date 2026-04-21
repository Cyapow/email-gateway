# Testing Guide

This project includes a comprehensive test suite for both the Go backend and the Next.js dashboard.

## Backend Tests (Go)

The backend tests cover authentication logic, SMTP session handling, API middleware, and database handlers.

### Prerequisites
- Go 1.26+
- SQLite (used for in-memory test database)

### Running Tests
To run all backend tests:
```bash
go test ./...
```

To run tests with verbose output:
```bash
go test -v ./...
```

### Key Test Areas
- `internal/auth`: JWT generation and validation.
- `internal/smtp`: SMTP SASL authentication and IP restriction logic.
- `internal/api`: Middleware and API handler integration tests.

## Frontend Tests (Next.js)

The dashboard tests use [Vitest](https://vitest.dev/) and [React Testing Library](https://testing-library.com/docs/react-testing-library/intro/).

### Prerequisites
- Node.js 18+
- npm

### Running Tests
Navigate to the `dashboard` directory and run:
```bash
cd dashboard
npm test
```

### Key Test Areas
- `src/context/AuthContext.test.tsx`: Tests session management, cookie handling, and user fetching.
- `src/app/page.test.tsx`: Tests the main dashboard email list and loading states.
- `src/app/services/page.test.tsx`: Tests service management, including listing and form interactions.

## Continuous Integration
It is recommended to run these tests in your CI/CD pipeline on every push.

### Example GitHub Action Snippet:
```yaml
- name: Run Backend Tests
  run: go test ./...

- name: Run Frontend Tests
  run: |
    cd dashboard
    npm install
    npm test
```
