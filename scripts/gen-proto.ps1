[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"

Write-Host "Proto generation placeholder for AI-learning-assistant."
Write-Host "Expected inputs:"
Write-Host "  - protoc installed and available on PATH"
Write-Host "  - protoc-gen-go installed"
Write-Host "  - protoc-gen-go-grpc installed"
Write-Host ""
Write-Host "Source protos currently live under proto/common, proto/user, proto/knowledge, and proto/agent."
Write-Host "Generated Go stubs are not checked in by this scaffold because the toolchain is not wired up yet."
Write-Host "Update this script with concrete protoc commands once generation paths are finalized."
