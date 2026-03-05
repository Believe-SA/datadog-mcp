# GitHub Actions CI/CD Pipeline

This document describes the GitHub Actions workflows set up for the DataDog MCP Server project.

## Overview

The project includes several GitHub Actions workflows that provide comprehensive CI/CD functionality:

- **CI Pipeline** (`ci.yml`) - Continuous integration for all pushes and pull requests
- **Release Pipeline** (`release.yml`) - Automated releases with multi-platform binary builds
- **PR Pipeline** (`pr.yml`) - Pull request specific checks and validation
- **Dependabot Pipeline** (`dependabot.yml`) - Automated dependency updates

## Workflows

### 1. CI Pipeline (`.github/workflows/ci.yml`)

**Triggers:**

- Push to `main`, `master`, or `develop` branches
- Pull requests to `main`, `master`, or `develop` branches

**Jobs:**

- **Test**: Runs unit tests and generates coverage reports
- **Lint**: Code formatting, linting, and security scanning
- **Security**: Vulnerability scanning with Trivy
- **Build**: Multi-platform binary builds
- **OpenAPI Lint**: OpenAPI specification validation
- **Integration Test**: End-to-end testing for pull requests

### 2. Release Pipeline (`.github/workflows/release.yml`)

**Triggers:**

- Git tags starting with `v*` (e.g., `v1.0.0`)
- Manual workflow dispatch

**Jobs:**

- **Release**: Creates GitHub release
- **Build**: Multi-platform binary builds (Linux, macOS, Windows)
- **Publish**: Uploads release assets with checksums
- **Homebrew**: Placeholder for Homebrew formula updates

**Supported Platforms:**

- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64)

### 3. PR Pipeline (`.github/workflows/pr.yml`)

**Triggers:**

- Pull request events (opened, synchronize, reopened)

**Jobs:**

- **PR Checks**: Basic validation and testing
- **Code Quality**: Comprehensive code analysis
- **Binary Test**: Binary functionality testing
- **OpenAPI Validation**: OpenAPI schema validation
- **PR Summary**: Generates summary of all checks

### 4. Dependabot Pipeline (`.github/workflows/dependabot.yml`)

**Triggers:**

- Daily schedule (2 AM UTC)
- Manual workflow dispatch

**Jobs:**

- **Update Dependencies**: Updates Go modules and creates PRs
- **Security Audit**: Runs security vulnerability checks

## Configuration Files

### Dependabot Configuration (`.github/dependabot.yml`)

Automatically updates:

- Go modules (weekly)
- GitHub Actions (weekly)

### Issue Templates

- **Bug Report** (`.github/ISSUE_TEMPLATE/bug_report.md`)
- **Feature Request** (`.github/ISSUE_TEMPLATE/feature_request.md`)

### Pull Request Template (`.github/pull_request_template.md`)

Standardized PR template with checklists for:

- Change type classification
- DataDog API context
- Testing requirements
- Code quality checks

## Secrets and Permissions

### Required Secrets

- `GITHUB_TOKEN` - Automatically provided by GitHub
- `DD_API_KEY` - DataDog API key (for testing, if needed)

### Repository Permissions

The workflows require the following permissions:

- `contents: read` - Read repository contents
- `security-events: write` - Upload security scan results
- `pull-requests: write` - Create and update pull requests

## Release Process

### Automatic Releases

1. Create and push a git tag: `git tag v1.0.0 && git push origin v1.0.0`
2. The release workflow automatically:
   - Creates a GitHub release
   - Builds binaries for all platforms
   - Uploads release assets with checksums

### Manual Releases

1. Go to Actions → Release workflow
2. Click "Run workflow"
3. Enter the version (e.g., `v1.0.0`)
4. Click "Run workflow"

## Monitoring and Notifications

### Status Checks

All workflows include status checks that must pass before:

- Merging pull requests
- Creating releases

### Security Scanning

- **Code**: Gitleaks for secret detection
- **Dependencies**: Go vulnerability scanning
- **OpenAPI**: Spectral linting

### Coverage Reports

- Code coverage is generated and uploaded to Codecov
- Coverage reports are available in the Actions logs
- HTML coverage reports are generated for local development

## Local Development

### Running Workflows Locally

You can test the workflows locally using [act](https://github.com/nektos/act):

```bash
# Install act
curl https://raw.githubusercontent.com/nektos/act/master/install.sh | sudo bash

# Run CI workflow
act push

# Run specific job
act -j test

# List available workflows
act -l
```

### Pre-commit Hooks

The project includes pre-commit hooks for local development:

```bash
# Install pre-commit hooks
make install-pre-commit

# Run pre-commit hooks
make pre-commit-run

# Run with auto-fix
make pre-commit-fix
```

## Troubleshooting

### Common Issues

1. **Build Failures**: Check the Actions logs for specific error messages
2. **Test Failures**: Run tests locally with `make test`
3. **Linting Issues**: Run `make lint` locally to fix formatting issues
4. **Binary Build Issues**: Ensure Go is properly installed and dependencies are available

### Debug Mode

To enable debug logging in workflows, add this to the workflow step:

```yaml
env:
  ACTIONS_STEP_DEBUG: true
```

### Workflow Permissions

If you encounter permission issues, ensure the repository has the correct permissions enabled in Settings → Actions → General.

## Contributing

When contributing to this project:

1. Create a feature branch from `main`
2. Make your changes
3. Ensure all tests pass locally
4. Push your changes and create a pull request
5. The CI pipeline will automatically run all checks
6. Address any failing checks before requesting review

## Best Practices

1. **Keep workflows fast**: Use caching and parallel jobs where possible
2. **Security first**: Always scan for vulnerabilities and secrets
3. **Test everything**: Include comprehensive test coverage
4. **Document changes**: Update documentation when adding new workflows
5. **Monitor usage**: Keep an eye on GitHub Actions usage and costs
