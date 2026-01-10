#!/bin/sh
set -e

REPO="wevans997-dev/secretparty-cli"
BINARY="sp"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

detect_os() {
    case "$(uname -s)" in
        Linux*)  echo "linux" ;;
        Darwin*) echo "darwin" ;;
        MINGW*|MSYS*|CYGWIN*) echo "windows" ;;
        *) echo "unknown" ;;
    esac
}

detect_arch() {
    case "$(uname -m)" in
        x86_64|amd64) echo "amd64" ;;
        arm64|aarch64) echo "arm64" ;;
        *) echo "unknown" ;;
    esac
}

main() {
    OS=$(detect_os)
    ARCH=$(detect_arch)

    if [ "$OS" = "unknown" ] || [ "$ARCH" = "unknown" ]; then
        echo "Error: Unsupported OS or architecture"
        echo "OS: $(uname -s), Arch: $(uname -m)"
        exit 1
    fi

    if [ "$OS" = "windows" ] && [ "$ARCH" = "arm64" ]; then
        echo "Error: Windows ARM64 is not supported"
        exit 1
    fi

    echo "Detected: ${OS}/${ARCH}"

    VERSION=$(curl -sI "https://github.com/${REPO}/releases/latest" | grep -i "^location:" | sed 's/.*tag\///' | tr -d '\r\n')
    
    if [ -z "$VERSION" ]; then
        echo "Error: Could not determine latest version"
        exit 1
    fi

    echo "Latest version: ${VERSION}"

    EXT="tar.gz"
    if [ "$OS" = "windows" ]; then
        EXT="zip"
    fi

    VERSION_NUM=$(echo "$VERSION" | sed 's/^v//')
    FILENAME="${BINARY}_${VERSION_NUM}_${OS}_${ARCH}.${EXT}"
    URL="https://github.com/${REPO}/releases/download/${VERSION}/${FILENAME}"

    echo "Downloading ${URL}..."
    
    TMPDIR=$(mktemp -d)
    trap 'rm -rf "$TMPDIR"' EXIT

    if command -v curl > /dev/null; then
        curl -sL "$URL" -o "${TMPDIR}/${FILENAME}"
    elif command -v wget > /dev/null; then
        wget -q "$URL" -O "${TMPDIR}/${FILENAME}"
    else
        echo "Error: curl or wget required"
        exit 1
    fi

    echo "Extracting..."
    cd "$TMPDIR"
    
    if [ "$EXT" = "zip" ]; then
        unzip -q "$FILENAME"
    else
        tar -xzf "$FILENAME"
    fi

    BINARY_PATH="${BINARY}"
    if [ "$OS" = "windows" ]; then
        BINARY_PATH="${BINARY}.exe"
    fi

    if [ ! -f "$BINARY_PATH" ]; then
        echo "Error: Binary not found in archive"
        exit 1
    fi

    echo "Installing to ${INSTALL_DIR}/${BINARY_PATH}..."
    
    if [ -w "$INSTALL_DIR" ]; then
        mv "$BINARY_PATH" "${INSTALL_DIR}/"
    else
        echo "Note: Requires sudo to install to ${INSTALL_DIR}"
        sudo mv "$BINARY_PATH" "${INSTALL_DIR}/"
    fi

    chmod +x "${INSTALL_DIR}/${BINARY_PATH}"

    echo ""
    echo "Successfully installed ${BINARY} ${VERSION} to ${INSTALL_DIR}/${BINARY_PATH}"
    echo ""
    echo "Run 'sp' to get started!"
}

main
