#!/bin/bash
mkdir -p bin
go build -ldflags="-s -w" -o bin/docli
