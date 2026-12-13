package handler

import (
	"CA_Portal_backend/router"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2/middleware/adaptor"
)

var fiberHandler = adaptor.FiberApp(router.NewApp())

// Handler is the serverless entrypoint for Vercel Go runtime.
func Handler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if origPath := q.Get("__path"); origPath != "" {
		q.Del("__path")
		if !strings.HasPrefix(origPath, "/") {
			origPath = "/" + origPath
		}
		r.URL.Path = origPath
		r.URL.RawQuery = q.Encode()
	}
	r.RequestURI = r.URL.String()
	fiberHandler(w, r)
}
