package binding

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	ginbinding "github.com/gin-gonic/gin/binding"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestQueryEnum_BindNameNumberAndCase(t *testing.T) {
	type reqObj struct {
		Kind QueryEnum[descriptorpb.FieldDescriptorProto_Type] `form:"kind"`
	}

	name := descriptorpb.FieldDescriptorProto_TYPE_STRING.String()
	mixedCase := randomCase(name)

	cases := []struct {
		name  string
		value string
	}{
		{name: "name", value: name},
		{name: "number", value: "9"},
		{name: "mixed-case", value: mixedCase},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.URL.RawQuery = url.Values{"kind": {tc.value}}.Encode()

			var got reqObj
			if err := ginbinding.Form.Bind(req, &got); err != nil {
				t.Fatalf("bind failed: %v", err)
			}

			if !got.Kind.Setted() {
				t.Fatalf("expected set=true")
			}
			if got.Kind.Enum() != descriptorpb.FieldDescriptorProto_TYPE_STRING {
				t.Fatalf("unexpected enum: %v", got.Kind.Enum())
			}
		})
	}
}

func TestQueryEnum_EmptyIsUnsetAndJSONNull(t *testing.T) {
	type reqObj struct {
		Kind QueryEnum[descriptorpb.FieldDescriptorProto_Type] `form:"kind" json:"kind"`
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.URL.RawQuery = url.Values{"kind": {""}}.Encode()

	var got reqObj
	if err := ginbinding.Form.Bind(req, &got); err != nil {
		t.Fatalf("bind failed: %v", err)
	}
	if got.Kind.Setted() {
		t.Fatalf("expected unset for empty input")
	}
	if got.Kind.Enum() != 0 {
		t.Fatalf("expected zero enum")
	}

	b, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if string(b) != `{"kind":null}` {
		t.Fatalf("unexpected json: %s", string(b))
	}
}

func TestQueryEnum_InvalidValue(t *testing.T) {
	type reqObj struct {
		Kind QueryEnum[descriptorpb.FieldDescriptorProto_Type] `form:"kind"`
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.URL.RawQuery = url.Values{"kind": {"not_an_enum"}}.Encode()

	var got reqObj
	err := ginbinding.Form.Bind(req, &got)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid enum value") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestQueryEnum_WithGinShouldBind(t *testing.T) {
	type reqObj struct {
		Kind  QueryEnum[descriptorpb.FieldDescriptorProto_Type] `form:"kind" json:"kind"`
		Title string                                            `form:"title" json:"title"`
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", func(c *gin.Context) {
		var req reqObj
		if err := c.ShouldBind(&req); err != nil {
			c.String(http.StatusBadRequest, err.Error())
			return
		}
		c.JSON(http.StatusOK, req)
	})

	httpReq := httptest.NewRequest(http.MethodGet, "/?kind=TYPE_BYTES&title=hello", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httpReq)

	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", w.Code, w.Body.String())
	}

	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("json decode failed: %v", err)
	}
	if got["kind"] != "TYPE_BYTES" {
		t.Fatalf("unexpected kind: %#v", got["kind"])
	}
	if got["title"] != "hello" {
		t.Fatalf("unexpected title: %#v", got["title"])
	}
}

func randomCase(s string) string {
	out := strings.Builder{}
	for i, r := range s {
		if i%2 == 0 {
			out.WriteRune(r)
			continue
		}
		if r >= 'a' && r <= 'z' {
			out.WriteRune(r - 32)
			continue
		}
		if r >= 'A' && r <= 'Z' {
			out.WriteRune(r + 32)
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}
