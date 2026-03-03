package binding

import (
	"net/http"
	"strings"

	ginbinding "github.com/gin-gonic/gin/binding"
)

// queryArray normalizes comma-separated query values into repeated form values,
// then delegates type conversion to Gin's form binder.
type queryArray struct{}

// QueryArray is a custom Gin binding.Binding implementation for query arrays.
var QueryArray queryArray

func (queryArray) Name() string {
	return "queryArray"
}

func (queryArray) Bind(req *http.Request, obj any) error {
	if err := req.ParseForm(); err != nil {
		return err
	}

	for key, values := range req.Form {
		normalized := make([]string, 0, len(values))
		for _, raw := range values {
			normalized = append(normalized, strings.Split(raw, ",")...)
		}
		req.Form[key] = normalized
	}

	return ginbinding.Form.Bind(req, obj)
}
