#!/bin/bash

# TAI (TerminalAI) Installation Script
# Version: 0.0.1

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
REPO="ahur-system/tai"
VERSION="0.0.1"
BINARY_NAME="tai"

# Detect OS and Architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

# Map architecture names
case $ARCH in
    x86_64)
        ARCH="amd64"
        ;;
    arm64|aarch64)
        ARCH="arm64"
        ;;
    *)
        echo -e "${RED}Error: Unsupported architecture: $ARCH${NC}"
        exit 1
        ;;
esac

# Map OS names
case $OS in
    linux)
        OS="linux"
        ;;
    darwin)
        OS="darwin"
        ;;
    *)
        echo -e "${RED}Error: Unsupported operating system: $OS${NC}"
        echo "Please download the binary manually from:"
        echo "https://github.com/$REPO/releases/tag/v$VERSION"
        exit 1
        ;;
esac

# Functions
print_header() {
    echo -e "${BLUE}"
    echo "████████  █████  ██"
    echo "   ██    ██   ██ ██"
    echo "   ██    ███████ ██"
    echo "   ██    ██   ██ ██"
    echo "   ██    ██   ██ ██"
    echo -e "${NC}"
    echo -e "${GREEN}TAI (TerminalAI) Installer v$VERSION${NC}"
    echo "Cross-platform CLI tool for AI-powered terminal assistance"
    echo
}

check_dependencies() {
    echo -e "${BLUE}Checking dependencies...${NC}"

    if ! command -v curl >/dev/null 2>&1; then
        echo -e "${RED}Error: curl is required but not installed.${NC}"
        echo "Please install curl and try again."
        exit 1
    fi

    echo -e "${GREEN}✓ curl found${NC}"
}

download_binary() {
    local binary_name="${BINARY_NAME}-${VERSION}-${OS}-${ARCH}"
    if [ "$OS" = "windows" ]; then
        binary_name="${binary_name}.exe"
    fi

    local download_url="https://github.com/$REPO/releases/download/v$VERSION/$binary_name"
    local temp_file="/tmp/$binary_name"

    echo -e "${BLUE}Downloading TAI for $OS-$ARCH...${NC}"
    echo "URL: $download_url"

    if curl -L --progress-bar "$download_url" -o "$temp_file"; then
        echo -e "${GREEN}✓ Download successful${NC}"
        echo "$temp_file"
    else
        echo -e "${RED}Error: Failed to download TAI binary${NC}"
        echo "Please check:"
        echo "1. Your internet connection"
        echo "2. The release exists at: https://github.com/$REPO/releases/tag/v$VERSION"
        exit 1
    fi
}

install_binary() {
    local temp_file="$1"
    local install_mode="$2"

    case $install_mode in
        "user")
            local install_dir="$HOME/.local/bin"
            echo -e "${BLUE}Installing TAI to user directory: $install_dir${NC}"

            # Create directory if it doesn't exist
            mkdir -p "$install_dir"

            # Copy binary
            cp "$temp_file" "$install_dir/$BINARY_NAME"
            chmod +x "$install_dir/$BINARY_NAME"

            echo -e "${GREEN}✓ TAI installed to $install_dir/$BINARY_NAME${NC}"

            # Check if ~/.local/bin is in PATH
            if [[ ":$PATH:" != *":$HOME/.local/bin:"* ]]; then
                echo -e "${YELLOW}Warning: $HOME/.local/bin is not in your PATH${NC}"
                echo "Add it to your shell profile:"
                echo "  echo 'export PATH=\"\$HOME/.local/bin:\$PATH\"' >> ~/.bashrc"
                echo "  source ~/.bashrc"
            fi
            ;;
        "system")
            local install_dir="/usr/local/bin"
            echo -e "${BLUE}Installing TAI to system directory: $install_dir${NC}"

            if [ ! -w "$install_dir" ]; then
                echo -e "${YELLOW}Need sudo permissions for system installation...${NC}"
                sudo cp "$temp_file" "$install_dir/$BINARY_NAME"
                sudo chmod +x "$install_dir/$BINARY_NAME"
            else
                cp "$temp_file" "$install_dir/$BINARY_NAME"
                chmod +x "$install_dir/$BINARY_NAME"
            fi

            echo -e "${GREEN}✓ TAI installed to $install_dir/$BINARY_NAME${NC}"
            ;;
        *)
            echo -e "${RED}Error: Invalid installation mode: $install_mode${NC}"
            exit 1
            ;;
    esac
}

setup_config() {
    echo -e "${BLUE}Setting up configuration...${NC}"

    # Initialize configuration
    if "$BINARY_NAME" config init >/dev/null 2>&1; then
        echo -e "${GREEN}✓ Configuration initialized${NC}"
        echo "Config location: $HOME/.config/ahur-system/tai/"
    else
        echo -e "${YELLOW}Warning: Could not initialize configuration${NC}"
        echo "You can run 'tai config init' manually after installation"
    fi
}

print_next_steps() {
    echo
    echo -e "${GREEN}🎉 Installation completed successfully!${NC}"
    echo
    echo -e "${BLUE}Next steps:${NC}"
    echo "1. Verify installation:"
    echo "   tai version"
    echo
    echo "2. Configure your AI provider:"
    echo "   tai config set provider openai"
    echo "   export OPENAI_API_KEY=your_api_key_here"
    echo
    echo "3. Try TAI:"
    echo "   tai ask \"What is the meaning of life?\""
    echo "   tai chat"
    echo
    echo "4. Get help:"
    echo "   tai --help"
    echo "   tai providers list"
    echo
    echo -e "${YELLOW}Note: Version 0.0.1 shows placeholder responses.${NC}"
    echo -e "${YELLOW}Real AI integration will be available in v0.1.0.${NC}"
    echo
    echo -e "${BLUE}Documentation:${NC} https://github.com/$REPO"
    echo -e "${BLUE}Issues:${NC} https://github.com/$REPO/issues"
}

cleanup() {
    local temp_file="$1"
    if [ -f "$temp_file" ]; then
        rm "$temp_file"
    fi
}

main() {
    print_header

    # Parse command line arguments
    local install_mode="user"
    local force=false

    while [[ $# -gt 0 ]]; do
        case $1 in
            --system)
                install_mode="system"
                shift
                ;;
            --user)
                install_mode="user"
                shift
                ;;
            --force)
                force=true
                shift
                ;;
            -h|--help)
                echo "TAI Installation Script"
                echo
                echo "Usage: $0 [options]"
                echo
                echo "Options:"
                echo "  --user     Install to ~/.local/bin (default)"
                echo "  --system   Install to /usr/local/bin (requires sudo)"
                echo "  --force    Force installation even if TAI is already installed"
                echo "  --help     Show this help message"
                echo
                echo "Examples:"
                echo "  $0                    # Install to user directory"
                echo "  $0 --system          # Install system-wide"
                echo "  curl -sSf https://raw.githubusercontent.com/$REPO/main/install.sh | bash"
                exit 0
                ;;
            *)
                echo -e "${RED}Unknown option: $1${NC}"
                echo "Use --help for usage information"
                exit 1
                ;;
        esac
    done

    # Check if TAI is already installed
    if command -v "$BINARY_NAME" >/dev/null 2>&1 && [ "$force" = false ]; then
        local current_version
        current_version=$("$BINARY_NAME" version 2>/dev/null | grep -o 'v[0-9]\+\.[0-9]\+\.[0-9]\+' | head -1 || echo "unknown")
        echo -e "${YELLOW}TAI is already installed ($current_version)${NC}"
        echo "Use --force to reinstall"
        exit 0
    fi

    echo -e "${BLUE}Target platform:${NC} $OS-$ARCH"
    echo -e "${BLUE}Installation mode:${NC} $install_mode"
    echo

    # Main installation process
    check_dependencies

    local temp_file
    temp_file=$(download_binary)

    install_binary "$temp_file" "$install_mode"

    # Verify installation
    echo -e "${BLUE}Verifying installation...${NC}"
    if command -v "$BINARY_NAME" >/dev/null 2>&1; then
        local installed_version
        installed_version=$("$BINARY_NAME" version 2>/dev/null | head -1 || echo "Version check failed")
        echo -e "${GREEN}✓ $installed_version${NC}"

        setup_config
        print_next_steps
    else
        echo -e "${RED}Error: TAI was installed but is not in PATH${NC}"
        echo "Please check your installation and PATH configuration"
        exit 1
    fi

    cleanup "$temp_file"
}

# Run main function with all arguments
main "$@"
