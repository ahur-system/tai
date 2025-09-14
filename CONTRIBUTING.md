# Contributing to TAI (TerminalAI)

Welcome to TAI! We're excited that you're interested in contributing to this AI-powered terminal assistant. This guide will help you get started with contributing to the project.

## 🎯 Project Overview

TAI (TerminalAI) is a cross-platform CLI tool that provides AI-powered terminal assistance with extensible provider support. It's built in Go and designed to be fast, reliable, and user-friendly.

## 🚀 Quick Start for Contributors

### Prerequisites

- **Go 1.21+**: [Install Go](https://golang.org/doc/install)
- **Git**: [Install Git](https://git-scm.com/downloads)
- **Make** (optional but recommended): Usually comes with your OS

### Setting Up Development Environment

1. **Fork and clone the repository**:
   ```bash
   git clone https://github.com/YOUR_USERNAME/tai.git
   cd tai
   ```

2. **Set up the upstream remote**:
   ```bash
   git remote add upstream https://github.com/ahur-system/tai.git
   ```

3. **Install dependencies and build**:
   ```bash
   make dev
   ```

4. **Verify the setup**:
   ```bash
   ./tai version
   ./tai config init
   ./tai providers list
   ```

## 🏗️ Development Workflow

### 1. Creating a Feature Branch

```bash
# Sync with upstream
git checkout main
git pull upstream main

# Create a feature branch
git checkout -b feature/your-feature-name
# or
git checkout -b fix/your-bug-fix
```

### 2. Making Changes

- Follow Go best practices and conventions
- Write clear, self-documenting code
- Add tests for new functionality
- Update documentation as needed

### 3. Testing Your Changes

```bash
# Run all tests
make test

# Build and test locally
make build
./tai version
./tai config show
./tai providers list

# Test with different providers (if applicable)
./tai providers test ollama
./tai ask "test question"
./tai chat
```

### 4. Committing Changes

We follow conventional commits:

```bash
git add .
git commit -m "feat: add new AI provider integration"
git commit -m "fix: resolve connection timeout issue"
git commit -m "docs: update installation instructions"
git commit -m "test: add provider validation tests"
```

### 5. Submitting a Pull Request

```bash
# Push your branch
git push origin your-branch-name

# Create a pull request on GitHub
```

## 📁 Project Structure

```
tai/
├── main.go                    # Application entry point
├── cmd/                      # CLI commands (Cobra)
│   ├── root.go              # Root command and global flags
│   ├── ask.go               # One-time question command
│   ├── chat.go              # Interactive chat command
│   ├── config.go            # Configuration management
│   └── providers.go         # Provider management
├── pkg/                     # Core packages
│   ├── ai/                  # AI provider implementations
│   │   ├── provider.go      # Provider interface and types
│   │   ├── client.go        # HTTP client with retry logic
│   │   └── registry.go      # Provider registry system
│   ├── config/              # Configuration management
│   └── terminal/            # Terminal UI components
├── templates/               # Provider configuration templates
├── .github/                 # GitHub workflows and templates
├── Makefile                 # Build automation
└── README.md               # Project documentation
```

## 🎨 Code Style Guidelines

### Go Code Style

- Follow standard Go formatting (`go fmt`)
- Use meaningful variable and function names
- Write godoc comments for exported functions
- Keep functions small and focused
- Handle errors explicitly and appropriately

### Example:

```go
// CreateClient creates a new AI client for the specified provider
func (r *ProviderRegistry) CreateClient(providerName string) (*HTTPClient, error) {
    provider, err := r.LoadProvider(providerName)
    if err != nil {
        return nil, fmt.Errorf("failed to load provider %s: %w", providerName, err)
    }
    
    return NewHTTPClient(provider), nil
}
```

### CLI Command Style

- Use Cobra framework conventions
- Provide helpful error messages
- Include usage examples in help text
- Support both flags and environment variables where appropriate

### Configuration Style

- Use YAML for configuration files
- Follow ahur-system directory conventions
- Provide sensible defaults
- Validate configuration inputs

## 🧪 Testing Guidelines

### Types of Tests

1. **Unit Tests**: Test individual functions and methods
2. **Integration Tests**: Test provider integrations
3. **CLI Tests**: Test command-line interface
4. **Cross-platform Tests**: Ensure compatibility across OS

### Writing Tests

```go
func TestProviderValidation(t *testing.T) {
    tests := []struct {
        name     string
        provider Provider
        wantErr  bool
    }{
        {
            name: "valid OpenAI provider",
            provider: Provider{
                Name:    "openai",
                BaseURL: "https://api.openai.com/v1",
                APIKey:  "${OPENAI_API_KEY}",
                Models:  []string{"gpt-4"},
            },
            wantErr: false,
        },
        // Add more test cases
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := validateProvider(tt.provider)
            if (err != nil) != tt.wantErr {
                t.Errorf("validateProvider() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
go test -cover ./...

# Run specific tests
go test -v ./pkg/ai/

# Run tests with race detection
go test -race ./...
```

## 🔌 Contributing to AI Provider Support

### Adding a New Provider

1. **Create provider template**:
   ```yaml
   # templates/newprovider.yaml
   name: "New Provider"
   description: "Description of the provider"
   base_url: "https://api.newprovider.com/v1"
   api_key: "${NEWPROVIDER_API_KEY}"
   request_format: "openai"  # or "anthropic" or "custom"
   models:
     - "model-1"
     - "model-2"
   ```

2. **Update provider registry** if needed
3. **Add tests for the new provider**
4. **Update documentation**

### Provider Integration Checklist

- [ ] Provider template created
- [ ] Authentication method implemented
- [ ] Request/response format handled
- [ ] Error handling implemented
- [ ] Connection testing working
- [ ] Models list accurate
- [ ] Documentation updated
- [ ] Tests added

## 📚 Documentation Contributions

### Types of Documentation

1. **Code Documentation**: Inline comments and godoc
2. **User Documentation**: README, usage guides
3. **Developer Documentation**: Contributing guides, architecture docs
4. **API Documentation**: Provider API integration details

### Documentation Standards

- Write clear, concise explanations
- Include practical examples
- Keep documentation up-to-date with code changes
- Use proper markdown formatting

### Updating Documentation

When making changes that affect users:

1. Update `README.md` if needed
2. Update `CHANGELOG.md`
3. Update command help text
4. Update provider templates if applicable

## 🐛 Bug Reports and Issues

### Before Reporting a Bug

1. **Search existing issues** to avoid duplicates
2. **Test with the latest version** of TAI
3. **Try to isolate the issue** to a specific command or provider
4. **Check provider status** (OpenAI, Anthropic status pages)

### Creating a Good Bug Report

Use our bug report template and include:

- **TAI version**: `tai version`
- **Operating system**: Linux, macOS, Windows + version
- **Provider**: OpenAI, Anthropic, OpenRouter, Ollama
- **Command used**: Exact command that failed
- **Error message**: Complete error output
- **Configuration**: `tai config show` (remove API keys)
- **Steps to reproduce**: Detailed reproduction steps

### Following Up on Issues

- **Respond to requests for information** promptly
- **Test proposed fixes** and report results
- **Close issues** when they're resolved

## 🔄 Release Process (for Maintainers)

### Version Numbering

We follow [Semantic Versioning](https://semver.org/):

- **MAJOR.MINOR.PATCH** (e.g., 1.2.3)
- **MAJOR**: Breaking changes
- **MINOR**: New features, backward compatible
- **PATCH**: Bug fixes, backward compatible

### Release Steps

1. **Update version** in `main.go`, `Makefile`, and `cmd/root.go`
2. **Update CHANGELOG.md** with release notes
3. **Create release PR** and merge to main
4. **Tag the release**: `git tag v1.2.3`
5. **Push tag**: `git push origin v1.2.3`
6. **Create GitHub release** with proper formatting
7. **Build and upload artifacts**

## 🌟 Recognition

Contributors are recognized in several ways:

- **CONTRIBUTORS.md**: Listed as project contributors
- **Release Notes**: Mentioned in changelog
- **GitHub**: Contributor badge on profile
- **Community**: Recognition in discussions and social media

## 🤝 Code of Conduct

### Our Pledge

We are committed to providing a friendly, safe, and welcoming environment for all contributors, regardless of level of experience, gender identity and expression, sexual orientation, disability, personal appearance, body size, race, ethnicity, age, religion, or nationality.

### Expected Behavior

- **Be respectful** and inclusive in communications
- **Be constructive** in feedback and criticism
- **Focus on what's best** for the community and project
- **Show empathy** towards other community members

### Unacceptable Behavior

- Harassment, discrimination, or inappropriate comments
- Personal attacks or trolling
- Publishing private information without permission
- Any conduct inappropriate in a professional setting

### Enforcement

Instances of unacceptable behavior may be reported to the project maintainers. All complaints will be reviewed and investigated, resulting in a response deemed necessary and appropriate to the circumstances.

## 💡 Getting Help

### Where to Get Help

1. **GitHub Discussions**: For questions and community discussion
2. **GitHub Issues**: For bug reports and feature requests
3. **Documentation**: Check README and inline documentation
4. **Code Review**: Ask questions in pull request comments

### Communication Channels

- **Primary**: GitHub Issues and Discussions
- **Code**: Pull request comments and reviews
- **Community**: GitHub Discussions for broader topics

## 🏆 Contributor Levels

### First-Time Contributors

- Start with issues labeled `good first issue`
- Focus on documentation improvements
- Small bug fixes and improvements
- Ask questions liberally - we're here to help!

### Regular Contributors

- Take on medium-complexity features
- Help review pull requests
- Mentor new contributors
- Contribute to architectural decisions

### Core Contributors

- Lead major feature development
- Make architectural decisions
- Review and merge pull requests
- Help maintain project direction

## 🎉 Thank You

Thank you for considering contributing to TAI! Every contribution, no matter how small, helps make this project better for everyone. Whether you're fixing a typo, reporting a bug, adding a feature, or helping other users, your contribution is valuable and appreciated.

**Happy coding!** 🚀

---

## Quick Reference

### Common Commands

```bash
# Development setup
make dev                          # Install deps and build
make build                        # Build for current platform
make test                        # Run tests
make clean                       # Clean build artifacts

# Testing
./tai version                    # Check version
./tai config show               # Show configuration
./tai providers list           # List providers
./tai providers test ollama    # Test provider connection
./tai ask "test question"      # Test AI interaction

# Git workflow
git checkout -b feature/name    # Create feature branch
git commit -m "feat: message"   # Commit with conventional format
git push origin branch-name     # Push changes
```

### File Locations

- **Main entry**: `main.go`
- **Commands**: `cmd/*.go`
- **AI logic**: `pkg/ai/*.go`
- **Config**: `pkg/config/*.go`
- **Templates**: `templates/*.yaml`
- **Tests**: `*_test.go`
- **Docs**: `*.md`

### Issue Labels

- `bug` - Something isn't working
- `enhancement` - New feature or request
- `documentation` - Improvements to documentation
- `good first issue` - Good for newcomers
- `help wanted` - Extra attention is needed
- `provider` - Related to AI provider integration
- `question` - Further information is requested

**Remember**: We're all here to build something amazing together! 🌟