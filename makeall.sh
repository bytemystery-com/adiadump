#!/bin/bash

CLEAN=0

go fmt ./...    
go vet ./... 
go get -u ./... # ???   
go mod tidy
go install github.com/chimanjain/gomajor/cmd/gomajor@latest
~/go/bin/gomajor list -a
if [[ ${CLEAN} -eq 1 ]] ; then
    go clean -cache -modcache
fi

command -v cloc >/dev/null 2>&1
if [[ $? -eq 0 ]] ; then
    cloc .
fi


GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" .

