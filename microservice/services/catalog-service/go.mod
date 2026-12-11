module microservice/catalog-service

go 1.21

require (
	github.com/gorilla/mux v1.8.1
	microservice/common v0.0.0
)

replace microservice/common => ../common
