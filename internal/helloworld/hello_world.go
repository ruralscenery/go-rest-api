package handler

import (
	"context"
	"log"
	"net/http"
	"rest-api/internal/auth"

	"github.com/danielgtaylor/huma/v2"
)

// Request/Response Structs
type HelloRequest struct {
	Name string `path:"name" example:"world"`
}
type HelloBody struct {
	Message string `json:"message"`
}
type HelloOutput struct {
	Body HelloBody
}

func Hello(ctx context.Context, req *HelloRequest) (*HelloOutput, error) {
	// 3. Return the new output struct with the HelloBody
	return &HelloOutput{
		Body: HelloBody{Message: "Hello, " + req.Name + "!"},
	}, nil
}

type TokenRequest struct {
}

type JWT struct {
	Token string `json:"token"`
}

func GenToken(ctx context.Context, req *TokenRequest) (*struct{ Body JWT }, error) {
	jwt := JWT{Token: "ooxx"}
	log.Print("run genToken", jwt.Token)
	// return &struct{Body HelloBody}{Body: HelloBody{Message: "ooxx"}}, nil
	return &struct{ Body JWT }{Body: jwt}, nil
}

type HelloController struct {
	API huma.API
}

func (c *HelloController) RegisterRoutes() {

	huma.Register(c.API, huma.Operation{
		OperationID: "get-v1-hello",
		Method:      http.MethodGet,
		Path:        "/hello/{name}",
		Summary:     "Say hello V1",
		Tags:        []string{"hello"},
	}, Hello)

	huma.Get(c.API, "/helloworld/{name}", Hello, huma.OperationTags("hello"))
	huma.Get(
		c.API,
		"/helloworld2/{name}",
		Hello,
		func(o *huma.Operation) {
			o.Tags = []string{"hello"}
			o.Errors = []int{404}
			o.Security = auth.RequiredSecurity
		}, func(o *huma.Operation) {})
}
