package binding_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/Zhang-Siyang/gin-binding/binding"
	ginbinding "github.com/gin-gonic/gin/binding"
	"google.golang.org/protobuf/types/descriptorpb"
)

func ExampleQueryArray() {
	type query struct {
		IDs  []int64  `form:"ids"`
		Tags []string `form:"tags"`
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.URL.RawQuery = url.Values{
		"ids":  {"1,2", "3"},
		"tags": {"foo,bar"},
	}.Encode()

	var q query
	if err := binding.QueryArray.Bind(req, &q); err != nil {
		fmt.Println("bind error:", err)
		return
	}

	fmt.Printf("ids=%v tags=%v\n", q.IDs, q.Tags)
	// Output:
	// ids=[1 2 3] tags=[foo bar]
}

func ExampleQueryEnum() {
	type query struct {
		Kind binding.QueryEnum[descriptorpb.FieldDescriptorProto_Type] `form:"kind"`
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.URL.RawQuery = url.Values{
		"kind": {"type_string"},
	}.Encode()

	var q query
	if err := ginbinding.Form.Bind(req, &q); err != nil {
		fmt.Println("bind error:", err)
		return
	}

	fmt.Printf("set=%v enum=%s\n", q.Kind.Setted(), q.Kind.String())
	// Output:
	// set=true enum=TYPE_STRING
}
