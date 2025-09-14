# Changelog

All notable changes to TAI (TerminalAI) will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2025-01-27

### Added
- **REAL AI INTEGRATION**: Complete AI provider integration with actual API responses
- **OpenAI Support**: Full integration with OpenAI GPT models (gpt-4, gpt-3.5-turbo)
- **Anthropic Support**: Complete integration with Anthropic Claude models
- **OpenRouter Support**: Access to multiple AI providers through OpenRouter
- **Ollama Support**: Local AI models through Ollama integration
- **Provider Registry System**: Dynamic loading of provider configurations from YAML files
- **HTTP Client with Retries**: Robust HTTP client with exponential backoff and error handling
- **Real Chat Mode**: Interactive conversations with actual AI responses and conversation history
- **Real Ask Command**: One-time questions with actual AI responses
- **Provider Testing**: Real connection testing with authentication validation
- **Context Management**: Conversation history maintained in chat mode
- **Error Handling**: Comprehensive error messages with actionable suggestions
- **Response Parsing**: Support for multiple AI provider response formats

### Changed
- **Version**: Updated from 0.0.1 to 0.1.0 following version management rules
- **Placeholder Responses**: Replaced all placeholder responses with real AI interactions
- **Provider Commands**: Updated to use actual provider connection testing
- **Chat Experience**: Enhanced with real AI responses and conversation memory
- **Error Messages**: Improved with specific guidance for authentication and connection issues

### Technical Implementation
- **AI Provider Interface**: Complete `AIClient` interface with Chat, GetModels, Test methods
- **Provider Registry**: YAML-based provider configuration loading system
- **HTTP Client**: Retry logic with configurable timeouts and error handling
- **Format Support**: OpenAI, Anthropic, and Ollama request/response formats
- **Environment Variables**: Automatic API key expansion from environment
- **Configuration Validation**: Provider config validation with helpful error messages

### API Support
- **OpenAI Format**: Full support for OpenAI chat completions API
- **Anthropic Format**: Complete integration with Anthropic Messages API
- **Ollama Format**: Local model support through Ollama generate API
- **Error Parsing**: Proper error response parsing for all provider types
- **Token Usage**: Display of token consumption and cost information

### User Experience
- **Real Conversations**: Users can now have actual conversations with AI models
- **Provider Flexibility**: Easy switching between different AI providers
- **Connection Feedback**: Clear status messages for connection testing
- **Authentication Guidance**: Helpful error messages for API key issues
- **Performance**: Real-time responses with timeout handling

### Breaking Changes
- Placeholder responses removed - all commands now require proper provider configuration
- Provider testing now performs actual connection tests instead of config validation only

### Security
- **API Key Handling**: Secure environment variable expansion
- **Request Validation**: Input sanitization and request format validation
- **Error Sanitization**: Safe error message display without exposing sensitive data

### Compatibility
- **Provider Configs**: Full compatibility with existing provider YAML configurations
- **Configuration**: Backward compatible with 0.0.1 configuration structure
- **Commands**: All existing commands work with enhanced functionality

## [0.0.1] - 2025-01-27

### Added
- **INITIAL**: First development version of TAI (TerminalAI)
- **Project Structure**: Complete Go project structure with proper organization
- **CLI Framework**: Cobra-based command line interface with comprehensive command structure
- **Configuration System**: Viper-based configuration management with ahur-system directory structure
- **Core Commands**: All essential commands implemented with placeholder functionality
  - `tai chat` - Interactive chat mode (placeholder responses)
  - `tai ask` - One-time question command (placeholder responses)
  - `tai config` - Configuration management with init, show, set, get subcommands
  - `tai providers` - Provider management with list, show, test, templates subcommands
  - `tai version` - Version information display
- **Build System**: Comprehensive Makefile with cross-platform build targets
- **Cross-Platform Support**: Build targets for Linux, macOS, Windows (amd64, arm64)
- **Installation Options**: User-only and system-wide installation modes
- **Configuration Structure**: ahur-system compliant configuration directory layout
- **Environment Variables**: Support for TAI_PROVIDER, API key variables, and config overrides
- **Provider Framework**: Extensible provider system ready for AI integration
- **Documentation**: Complete README with usage examples and development guidelines
- **Version Management**: Consistent version handling across all project files

### Technical Details
- **Go Version**: Requires Go 1.21 or later
- **Dependencies**: Cobra v1.10.1, Viper v1.21.0
- **Binary Size**: Single executable with no external dependencies
- **Configuration Path**: `~/.config/ahur-system/tai/`
- **Build Targets**: Linux/macOS/Windows for amd64 and arm64 architectures
- **Installation Modes**: Support for both `~/.local/bin` and `/usr/local/bin`

### Development Features
- **Development Workflow**: Complete build, test, and development commands
- **Code Quality**: Formatted code structure ready for linting and security checks
- **Cross-Platform Builds**: Automated builds for all supported platforms
- **Version Consistency**: Version constant properly managed across all files

### Notes
- This is a foundation release establishing the project structure
- AI provider integration (OpenAI, Anthropic, etc.) will be added in v0.1.0
- All chat and ask commands show placeholder responses until v0.1.0
- Configuration system is fully functional and ready for provider integration
- Provider framework is implemented but actual API calls will come in v0.1.0

### Breaking Changes
- N/A (initial release)

### Security
- File permissions set to 0755 for directories, 0644 for config files
- API key masking implemented in configuration display
- Secure configuration directory structure following ahur-system standards

### Compatibility
- **Go**: 1.21+ required
- **Platforms**: Linux, macOS, Windows
- **Architectures**: amd64, arm64
- **Configuration**: Forward compatible with planned v0.1.0 features

---

## Upcoming Releases

### [0.1.0] - Planned
- **AI Integration**: OpenAI GPT integration with real API responses
- **Session Management**: Persistent conversation history with SQLite
- **Credential Management**: Encrypted API key storage using system keyring
- **Provider Templates**: Automatic provider configuration setup
- **Real Responses**: Replace placeholder responses with actual AI interactions

### [0.2.0] - Planned  
- **Multi-Provider**: Anthropic Claude and OpenRouter integration
- **Local Models**: Ollama support for local AI models
- **Advanced Config**: Enhanced configuration options and profiles
- **Shell Integration**: Bash, zsh, fish completion support

### [1.0.0] - Planned
- **Plugin System**: Extensible plugin architecture
- **Advanced Features**: Context awareness, advanced session management
- **Performance**: Optimized performance and reduced startup time
- **Package Distribution**: Official packages for major Linux distributions