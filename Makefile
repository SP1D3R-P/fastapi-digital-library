

.PHONY : run 


run :

	go run backend/cmd/*

build : 
	go mod tidy 

build_doc : 
	go install github.com/swaggo/swag/cmd/swag@latest
	cd backend ; swag init --parseDependency --parseInternal -g cmd/main.go -o ../docs 