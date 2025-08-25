#!/bin/bash

export DB_DRIVER=sqlite
export DB_NAME=:memory:
go test -v -race ./...