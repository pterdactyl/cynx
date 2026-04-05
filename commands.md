# Cynx Commands

## Run App (Dev)
go run main.go

## Build Binary
go build -o cynx

## Move Binary to Global Path
sudo cp cynx /usr/local/bin/cynx

## Run Globally (after moving)
cynx

## Rebuild After Code Changes
go build -o cynx
sudo cp cynx /usr/local/bin/cynx

## Format Code
go fmt ./...

## Clean Build Cache
go clean

## List Files
ls -la

## Remove Old Binary
rm cynx

## Check Binary Location
which cynx

## Project Folder Check
pwd

## View Session File
cat .cynx/session_state.json

## View Project Memory (if exists)
cat .cynx/project_memory.json