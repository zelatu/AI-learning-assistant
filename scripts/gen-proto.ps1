[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$ProtoRoot = Join-Path $Root "proto"
$OutDir = Join-Path $ProtoRoot "gen"

New-Item -ItemType Directory -Force -Path $OutDir | Out-Null

$ProtoFiles = @(
  (Join-Path $ProtoRoot "common/common.proto")
  (Join-Path $ProtoRoot "user/user.proto")
  (Join-Path $ProtoRoot "knowledge/knowledge.proto")
  (Join-Path $ProtoRoot "agent/agent.proto")
)

Write-Host "Generating Go proto stubs into $OutDir"

protoc `
  --proto_path=$ProtoRoot `
  --go_out=$Root `
  --go_opt=paths=source_relative `
  --go-grpc_out=$Root `
  --go-grpc_opt=paths=source_relative `
  $ProtoFiles

Write-Host "Proto generation completed."
