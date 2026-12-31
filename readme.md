set GOOS=windows
set GOARCH=amd64
go build -o mbs.exe

set GOOS=linux
set GOARCH=amd64
go build -o mbs

Admin0100590.