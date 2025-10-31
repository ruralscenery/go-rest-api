build:
	go build main.go

buildwin:
	GOOS=windows GOARCH=amd64 go build -o main.exe ./main.go
	
run:
	go run main.go