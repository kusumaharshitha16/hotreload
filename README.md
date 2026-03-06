# Hotreload CLI Tool

Hotreload is a CLI tool that watches Go project files and automatically rebuilds and restarts the server when code changes.

## Features

- Watches project files for changes
- Automatically rebuilds Go project
- Restarts server after successful build
- Streams server logs in real time

## Usage

Run the tool using:

go run ./cmd/hotreload --root ./testserver --build "go build -o server.exe ./testserver" --exec "server.exe"

## Demo

1. Start hotreload
2. Modify testserver/main.go
3. Save file
4. Server rebuilds and restarts automatically
