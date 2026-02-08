# Contributing to WebhookLab

Thank you for considering contributing to WebhookLab! We welcome contributions from the community.

## Code of Conduct

- Be respectful and inclusive
- Focus on constructive feedback
- Help others learn and grow
- Keep discussions professional

## How to Contribute

### Reporting Bugs

1. **Search existing issues** to avoid duplicates
2. **Use the bug report template** when creating new issues
3. **Include:**
   - Clear description of the problem
   - Steps to reproduce
   - Expected vs actual behavior
   - Environment details (OS, Docker version, etc.)
   - Relevant logs or screenshots

### Suggesting Features

1. **Check the roadmap** in README.md
2. **Search existing feature requests**
3. **Open a discussion** before starting work on large features
4. **Describe:**
   - Use case and problem being solved
   - Proposed solution
   - Alternative approaches considered

### Pull Requests

#### Before You Start

1. **Fork the repository** and create a branch from `master`
2. **Discuss large changes** in an issue first
3. **One pull request per feature/fix** (keep changes focused)

#### Development Setup

```bash
# Clone your fork
git clone https://github.com/YOUR_USERNAME/webhooklab
cd webhooklab

# Add upstream remote
git remote add upstream https://github.com/ORIGINAL_REPO/webhooklab

# Create feature branch
git checkout -b feature/your-feature-name

# Start development environment
docker-compose up -d

# Make your changes...

# Run tests
docker-compose exec api go test ./...

# Check code formatting
docker-compose exec api go fmt ./...
```

#### Code Standards

**Go Backend:**
- Follow [Effective Go](https://golang.org/doc/effective_go.html) guidelines
- Use `gofmt` for formatting
- Add tests for new features
- Keep functions focused and small
- Document exported functions and types

**Frontend:**
- Follow Alpine.js best practices
- Use Tailwind utility classes
- Keep JavaScript minimal and focused
- Test across Chrome, Firefox, Safari

#### Commit Messages

Use clear, descriptive commit messages:

```
feat: add webhook replay functionality

- Add replay button to webhook detail view
- Implement API endpoint for webhook replay
- Add tests for replay functionality

Closes #123
```

**Commit Message Format:**
- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation changes
- `style:` - Code style changes (formatting, etc.)
- `refactor:` - Code refactoring
- `test:` - Test additions or changes
- `chore:` - Maintenance tasks

#### Pull Request Process

1. **Update documentation** if needed (README.md, API.md, etc.)
2. **Add tests** for new features
3. **Ensure all tests pass** (`docker-compose exec api go test ./...`)
4. **Update CHANGELOG.md** with your changes
5. **Fill out PR template** completely
6. **Request review** from maintainers

#### Review Process

- Maintainers will review within 2-3 business days
- Address review feedback promptly
- Keep discussions focused and professional
- Be open to suggestions and improvements

## Development Guidelines

### Backend Architecture

```
internal/
├── api/          # HTTP handlers (Gin routes)
├── auth/         # Authentication logic
├── database/     # Database models and queries
├── email/        # Email sending
├── middleware/   # HTTP middleware
└── models/       # Data structures
```

### Adding a New API Endpoint

1. Define route in `cmd/server/main.go`
2. Implement handler in `internal/api/`
3. Add database queries in `internal/database/`
4. Add tests in `*_test.go` files
5. Document in `API.md`

### Adding a New Feature

1. **Design first** - discuss in an issue
2. **Write tests** - TDD approach preferred
3. **Implement incrementally** - small, focused commits
4. **Document** - update README.md, API.md, etc.
5. **Test thoroughly** - manual + automated testing

### Database Migrations

```bash
# Create new migration
cat > migrations/00X_description.sql << 'EOF'
-- Add your migration SQL here
EOF

# Migrations run automatically on container start
docker-compose restart api
```

### Testing

```bash
# Run all tests
docker-compose exec api go test ./...

# Run specific package tests
docker-compose exec api go test ./internal/api

# Run with coverage
docker-compose exec api go test -cover ./...

# Verbose output
docker-compose exec api go test -v ./...
```

## Release Process

(For maintainers)

1. Update version in `README.md` and `CHANGELOG.md`
2. Create git tag: `git tag -a v1.0.0 -m "Release v1.0.0"`
3. Push tag: `git push origin v1.0.0`
4. GitHub Actions will build and publish Docker images
5. Update release notes on GitHub

## Getting Help

- **Documentation:** Start with README.md, API.md, QUICKSTART.md
- **Issues:** Search existing issues or create a new one
- **Discussions:** Use GitHub Discussions for questions
- **Email:** support@drivensolutions.xyz (for security issues)

## Recognition

Contributors will be recognized in:
- CHANGELOG.md for each release
- GitHub contributor graphs
- Special thanks in release notes for significant contributions

Thank you for making WebhookLab better! 🚀
