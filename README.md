# TAI (TerminalAI) - v0.1.0

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-blue)](https://golang.org/doc/install)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Release](https://img.shields.io/badge/Release-v0.1.0-green)](https://github.com/ahur-system/tai/releases)

TAI (TerminalAI) is a cross-platform CLI tool that provides AI-powered terminal assistance and automation. Built in Go as a single binary with extensible AI provider support.

> **Note**: This is version 0.1.0 - now with **real AI integration**! Chat with OpenAI, Anthropic, OpenRouter, and local Ollama models.

## 🚀 Features

### Current (v0.1.0)
- ✅ **Real AI Integration** - Chat with actual AI models, not placeholders!
- ✅ **OpenAI GPT Support** - Full integration with GPT-4, GPT-3.5-turbo models
- ✅ **Anthropic Claude Support** - Complete integration with Claude-3 models
- ✅ **OpenRouter Support** - Access multiple providers through OpenRouter
- ✅ **Ollama Support** - Local AI models with privacy-focused approach
- ✅ **Interactive Chat Mode** - Real conversations with conversation history
- ✅ **Provider Framework** - Extensible YAML-based provider system
- ✅ **Connection Testing** - Real API connection validation
- ✅ **Cross-platform CLI** built with Cobra framework
- ✅ **Configuration management** using ahur-system directory structure
- ✅ **Single binary** distribution with no dependencies

### Coming Soon (v0.2.0)
- 🔄 **Session persistence** with SQLite database
- 🔄 **API key management** with system keyring encryption
- 🔄 **Streaming responses** for real-time AI interaction
- 🔄 **Custom provider wizard** for adding new AI services
- 🔄 **Shell completion** for bash, zsh, and fish

## 📦 Installation

### Option 1: Download Pre-built Binary (Recommended)

```bash
# Download for your platform from GitHub releases
curl -L https://github.com/ahur-system/tai/releases/download/v0.1.0/tai-0.1.0-linux-amd64 -o tai
chmod +x tai
sudo mv tai /usr/local/bin/
```

### Option 2: Build from Source

```bash
# Prerequisites: Go 1.21+
git clone https://github.com/ahur-system/tai.git
cd tai
make build
sudo make install
```

### Option 3: Install to User Directory

```bash
# Build and install to ~/.local/bin
make install-user
# Ensure ~/.local/bin is in your PATH
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
```

## 🎯 Quick Start

### 1. Initialize Configuration

```bash
# Create configuration directory and default config
tai config init
```

### 2. Set Your Preferred Provider and API Key

```bash
# Configure provider
tai config set default_provider openai

# Set API key for real AI responses
export OPENAI_API_KEY=your_api_key_here

# Or use other providers
export ANTHROPIC_API_KEY=your_anthropic_key
export OPENROUTER_API_KEY=your_openrouter_key
```

### 3. Test the CLI

```bash
# Show version
tai version

# Check configuration
tai config show

# Try interactive chat with real AI
tai chat

# Ask a question and get a real AI response
tai ask "How do I list files in Linux?"

# Test provider connection
tai providers test openai
```

## 🛠️ Commands

### Core Commands

```bash
tai chat                          # Interactive chat mode
tai ask "your question"          # One-time question
tai version                      # Show version information
tai help                         # Show help
```

### Configuration Management

```bash
tai config init                  # Initialize configuration
tai config show                  # Show current configuration
tai config set provider openai   # Set default provider
tai config set model gpt-4      # Set default model
tai config get provider         # Get specific setting
```

### Provider Management

```bash
tai providers list              # List available providers
tai providers show openai       # Show provider details
tai providers test openai       # Test provider connection
tai providers templates         # Show provider templates
```

## ⚙️ Configuration

TAI follows the `ahur-system` directory structure:

```
~/.config/ahur-system/tai/
├── config.yaml               # Main configuration
├── data.db                   # SQLite database (v0.1.0+)
└── providers/                # Provider configurations (v0.1.0+)
    ├── openai.yaml           # OpenAI provider config
    ├── anthropic.yaml        # Anthropic provider config
    └── custom.yaml           # Custom provider configs
```

### Sample Configuration (config.yaml)

```yaml
default_provider: "openai"

profiles:
  default:
    provider: "openai"
    model: "gpt-4"
  coding:
    provider: "anthropic"  
    model: "claude-3-sonnet"

verbose: false
```

### Environment Variables

```bash
# Provider selection
export TAI_PROVIDER=openai

# API Keys (for v0.1.0+)
export OPENAI_API_KEY=your_openai_key
export ANTHROPIC_API_KEY=your_anthropic_key
export OPENROUTER_API_KEY=your_openrouter_key

# Configuration override
export TAI_CONFIG=/path/to/custom/config.yaml
```

## 🏗️ Development

### Prerequisites

- Go 1.21 or later
- Make (optional, but recommended)

### Building

```bash
# Clone repository
git clone https://github.com/ahur-system/tai.git
cd tai

# Install dependencies and build
make dev

# Or manually:
go mod tidy
go build -o tai .
```

### Development Commands

```bash
make build           # Build for current platform
make build-all       # Cross-platform builds
make test           # Run tests
make clean          # Clean build artifacts
make tidy           # Tidy Go modules
make fmt            # Format code
make lint           # Run linter (requires golangci-lint)
make dev            # Quick development cycle
```

### Testing

```bash
# Run all tests
make test

# Test specific functionality
./tai version
./tai config show
./tai providers list
```

## 📋 Version 0.1.0 Status

This release brings **real AI integration** to TAI:

### ✅ Completed
- **Real AI Integration**: Complete integration with OpenAI, Anthropic, OpenRouter, and Ollama
- **Interactive Chat**: Actual conversations with AI models with conversation history
- **Provider System**: YAML-based extensible provider configuration system
- **Connection Testing**: Real API connection validation and error handling
- **HTTP Client**: Robust client with retry logic and proper error handling
- **Multiple Formats**: Support for OpenAI, Anthropic, and Ollama API formats
- **Project Structure**: Complete Go project with professional organization
- **Build System**: Comprehensive Makefile with cross-platform builds
- **Documentation**: Complete documentation with real usage examples

### 🎉 New in v0.1.0
- **OpenAI GPT Models**: Full support for GPT-4, GPT-4-turbo, GPT-3.5-turbo
- **Anthropic Claude Models**: Complete integration with Claude-3 Opus, Sonnet, Haiku
- **OpenRouter Access**: Unified access to multiple AI providers
- **Local Ollama Models**: Privacy-focused local AI with no API costs
- **Real Responses**: No more placeholder text - actual AI conversations!
- **Provider Testing**: `tai providers test` performs real connection tests
- **Error Handling**: Helpful error messages with actionable solutions

### 📝 Usage Notes for v0.1.0
- **API Keys Required**: Set environment variables for your chosen providers
- **Real Costs**: API calls will consume credits/tokens from your provider accounts
- **Local Option**: Use Ollama for free, private, local AI without API keys
- **Connection Required**: Internet connection needed for cloud providers
- **Model Selection**: Choose appropriate models for your use case and budget

## 🗺️ Roadmap

### v0.1.0 - AI Integration ✅ COMPLETED
- ✅ OpenAI GPT integration with real responses
- ✅ Anthropic Claude integration
- ✅ OpenRouter multi-provider support
- ✅ Ollama local model support
- ✅ Real connection testing and error handling

### v0.2.0 - Multi-Provider Support
- Anthropic Claude integration
- OpenRouter support
- Local model support (Ollama)
- Advanced configuration options

### v1.0.0 - Production Ready
- Plugin system
- Advanced session management
- Performance optimizations
- Package manager distribution

## 🤝 Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

### Development Focus Areas
- AI provider implementations
- Session management features
- Configuration improvements
- Cross-platform testing
- Documentation updates

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🔗 Links

- **Repository**: https://github.com/ahur-system/tai
- **Issues**: https://github.com/ahur-system/tai/issues
- **Releases**: https://github.com/ahur-system/tai/releases
- **Documentation**: https://github.com/ahur-system/tai/wiki

## 🙏 Acknowledgments

- Built with [Cobra](https://github.com/spf13/cobra) CLI framework
- Configuration powered by [Viper](https://github.com/spf13/viper)
- Follows [ahur-system](https://github.com/ahur-system) conventions

## 📞 Support

- **Issues**: Report bugs and request features via GitHub Issues
- **Discussions**: Join conversations in GitHub Discussions
- **Documentation**: Check the Wiki for detailed guides

---

**TAI v0.1.0** - Real AI integration is here! Chat with GPT-4, Claude, and more! 🚀