This directory contains Git hooks for the Argho project.

## Pre-commit Hook

The `pre-commit` hook automatically runs before each commit to ensure code quality.

### Setup

1. Make the hook executable:

```bash
chmod +x pre-commit
```

2. Copy to .git/hooks directory:

```bash
cp pre-commit ../.git/hooks/pre-commit
```

### What it does

- Formats code with `go fmt`
- Runs `go vet` checks
- Runs tests with race detector

### Bypass (not recommended)

```bash
git commit --no-verify
```
