# Contributing to fiatconnect-go

Thank you for your interest in contributing to fiatconnect-go! This document provides guidelines and instructions for contributing.

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/your-username/fiatconnect-go.git`
3. Create a feature branch: `git checkout -b feature/your-feature-name`
4. Make your changes
5. Run tests: `make test`
6. Commit your changes: `git commit -am 'Add new feature'`
7. Push to your fork: `git push origin feature/your-feature-name`
8. Create a Pull Request

## Development Setup

### Prerequisites

- Go 1.21 or higher
- Make (optional, for using Makefile commands)

### Installation

```bash
# Install dependencies
make install

# Run tests
make test

# Format code
make fmt

# Run linter
make lint
```

## Code Style

- Follow standard Go conventions and formatting
- Run `go fmt` on all code before committing
- Use meaningful variable and function names
- Add comments for exported functions and complex logic
- Keep functions small and focused on a single responsibility

## Testing

- Write tests for all new functionality
- Ensure all tests pass before submitting a PR
- Aim for good test coverage
- Use table-driven tests where appropriate

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage
```

## Pull Request Guidelines

- Create focused PRs that address a single concern
- Include tests for new functionality
- Update documentation as needed
- Reference any related issues in the PR description
- Ensure CI checks pass before requesting review

## Commit Messages

Follow conventional commit format:

- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation changes
- `test:` Adding or updating tests
- `refactor:` Code refactoring
- `chore:` Maintenance tasks

Example: `feat: add nonce validation for SIWE authentication`

## Implementation Priorities

The following areas need implementation and are good starting points for contributions:

### High Priority

1. **Nonce Management**
   - Implement nonce validation in `internal/routes/auth.go`
   - Add nonce storage (Redis recommended)
   - Prevent replay attacks

2. **Quote System**
   - Implement quote calculation logic
   - Add quote storage and expiration
   - Integrate with pricing APIs

3. **Account Management**
   - Implement fiat account schema validation
   - Add account storage (database required)
   - Implement account retrieval and deletion

### Medium Priority

4. **KYC Integration**
   - Implement KYC schema validation
   - Add KYC verification process integration
   - Implement status tracking

5. **Transfer Processing**
   - Implement transfer creation and storage
   - Add blockchain integration for crypto transfers
   - Implement transfer status updates

### Low Priority

6. **Webhook Support**
   - Implement webhook notifications
   - Add webhook signature verification

7. **Rate Limiting**
   - Add rate limiting middleware
   - Implement per-user rate limits

## Architecture Guidelines

- Keep business logic separate from HTTP handlers
- Use dependency injection for testability
- Follow the existing package structure
- Maintain clear separation of concerns

## Questions?

Feel free to open an issue for:
- Bug reports
- Feature requests
- Implementation questions
- General discussion

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
