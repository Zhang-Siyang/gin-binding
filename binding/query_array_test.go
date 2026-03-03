package binding

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestQueryArrayBind_MultiValue(t *testing.T) {
	type reqObj struct {
		IDs       []int64  `form:"ids"`
		Tags      []string `form:"tags"`
		SingleInt int64    `form:"singleInt"`
	}

	t.Run("repeated key", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.URL.RawQuery = url.Values{
			"ids":       {"1", "2", "3"},
			"tags":      {"foo", "bar", "baz"},
			"singleInt": {"7"},
		}.Encode()

		var got reqObj
		if err := QueryArray.Bind(req, &got); err != nil {
			t.Fatalf("bind failed: %v", err)
		}

		if len(got.IDs) != 3 || got.IDs[0] != 1 || got.IDs[1] != 2 || got.IDs[2] != 3 {
			t.Fatalf("unexpected IDs: %#v", got.IDs)
		}
		if len(got.Tags) != 3 || got.Tags[0] != "foo" || got.Tags[1] != "bar" || got.Tags[2] != "baz" {
			t.Fatalf("unexpected tags: %#v", got.Tags)
		}
		if got.SingleInt != 7 {
			t.Fatalf("unexpected singleInt: %d", got.SingleInt)
		}
	})

	t.Run("comma-separated key", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.URL.RawQuery = url.Values{
			"ids":       {"1,2,3"},
			"tags":      {"foo,bar,baz"},
			"singleInt": {"7"},
		}.Encode()

		var got reqObj
		if err := QueryArray.Bind(req, &got); err != nil {
			t.Fatalf("bind failed: %v", err)
		}

		if len(got.IDs) != 3 || got.IDs[0] != 1 || got.IDs[1] != 2 || got.IDs[2] != 3 {
			t.Fatalf("unexpected IDs: %#v", got.IDs)
		}
		if len(got.Tags) != 3 || got.Tags[0] != "foo" || got.Tags[1] != "bar" || got.Tags[2] != "baz" {
			t.Fatalf("unexpected tags: %#v", got.Tags)
		}
		if got.SingleInt != 7 {
			t.Fatalf("unexpected singleInt: %d", got.SingleInt)
		}
	})

	t.Run("mixed style", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.URL.RawQuery = "ids=1,2&ids=3&tags=alpha,beta&tags=gamma"

		var got reqObj
		if err := QueryArray.Bind(req, &got); err != nil {
			t.Fatalf("bind failed: %v", err)
		}

		if len(got.IDs) != 3 || got.IDs[0] != 1 || got.IDs[1] != 2 || got.IDs[2] != 3 {
			t.Fatalf("unexpected IDs: %#v", got.IDs)
		}
		if len(got.Tags) != 3 || got.Tags[0] != "alpha" || got.Tags[1] != "beta" || got.Tags[2] != "gamma" {
			t.Fatalf("unexpected tags: %#v", got.Tags)
		}
	})
}
