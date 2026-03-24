#!/bin/bash

set -e

# Repository info
REPO="zabit82/pbr-tool"
BINARY_NAME="pbr-tool"
INSTALL_DIR="/usr/local/bin"

# Check OS
OS="$(uname -s)"
if [ "$OS" = "Darwin" ]; then
    echo "Error: macOS is not supported."
    exit 1
elif [ "$OS" != "Linux" ]; then
    echo "Error: Only Linux is supported."
    exit 1
fi

# Check Architecture
ARCH="$(uname -m)"
case "$ARCH" in
    x86_64|amd64)
        ASSET_NAME="${BINARY_NAME}-linux-amd64"
        ;;
    aarch64|arm64)
        ASSET_NAME="${BINARY_NAME}-linux-arm64"
        ;;
    *)
        echo "Error: Architecture $ARCH is not supported."
        exit 1
        ;;
esac

echo "Fetching latest release information for $REPO..."
LATEST_RELEASE_URL="https://api.github.com/repos/$REPO/releases/latest"
DOWNLOAD_URL=$(curl -s "$LATEST_RELEASE_URL" | grep "browser_download_url.*$ASSET_NAME\"" | cut -d '"' -f 4)

if [ -z "$DOWNLOAD_URL" ]; then
    echo "Error: Could not find download link for $ASSET_NAME."
    exit 1
fi

echo "Downloading from $DOWNLOAD_URL ..."
TMP_FILE="/tmp/${BINARY_NAME}_download"
curl -L -o "$TMP_FILE" "$DOWNLOAD_URL"

echo "Installing $BINARY_NAME to $INSTALL_DIR ..."
chmod +x "$TMP_FILE"

# Attempt to move the file
if [ -w "$INSTALL_DIR" ]; then
    mv "$TMP_FILE" "$INSTALL_DIR/$BINARY_NAME"
else
    echo "Root privileges are required to install to $INSTALL_DIR. Prompting for password..."
    sudo mv "$TMP_FILE" "$INSTALL_DIR/$BINARY_NAME"
fi

echo "Installation completed successfully! You can run the tool using the command: $BINARY_NAME"
