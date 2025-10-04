package main

import (
	"net/http"
)

func (app *application) conflict(w http.ResponseWriter, r *http.Request, err error) {
	// log.Printf("conflict error: %s path: %s url: %s", err, r.Method, r.URL.Path)
	app.logger.Errorf("conflict error: %s path: %s url: %s", err, r.Method, r.URL.Path)
	WriteJsonError(w, http.StatusConflict, "Conflict")
}

func (app *application) forbiddenResponse(w http.ResponseWriter, r *http.Request) {
	// log.Printf("conflict error: %s path: %s url: %s", err, r.Method, r.URL.Path)
	app.logger.Warnf("Forbidden, path: %s url: %s", r.Method, r.URL.Path)
	WriteJsonError(w, http.StatusForbidden, "forbidden")
}

func (app *application) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	// log.Printf("internal server error: %s path: %s url: %s", err, r.Method, r.URL.Path)
	app.logger.Errorf("internal server error: %s path: %s url: %s", err, r.Method, r.URL.Path)
	WriteJsonError(w, http.StatusInternalServerError, "An internal server error has occurred")
}

func (app *application) badRequest(w http.ResponseWriter, r *http.Request, err error) {
	// log.Printf("bad request: %s path: %s url: %s", err, r.Method, r.URL.Path)
	app.logger.Warnf("bad request: %s path: %s url: %s", err, r.Method, r.URL.Path)
	WriteJsonError(w, http.StatusBadRequest, err.Error())
}

func (app *application) notFound(w http.ResponseWriter, r *http.Request, err error) {
	//log.Printf("not found: %s path: %s url: %s", err, r.Method, r.URL.Path)
	app.logger.Warnf("not found: %s path: %s url: %s", err, r.Method, r.URL.Path)
	WriteJsonError(w, http.StatusNotFound, "Not Found")
}

func (app *application) unauthorizedErr(w http.ResponseWriter, r *http.Request, err error) {
	//log.Printf("not found: %s path: %s url: %s", err, r.Method, r.URL.Path)
	app.logger.Warnf("unauthorized error: %s path: %s url: %s", err, r.Method, r.URL.Path)
	WriteJsonError(w, http.StatusNotFound, "unauthorized")
}
func (app *application) unauthorizedBasicErr(w http.ResponseWriter, r *http.Request, err error) {
	//log.Printf("not found: %s path: %s url: %s", err, r.Method, r.URL.Path)
	app.logger.Warnf("unauthorized basic error: %s path: %s url: %s", err, r.Method, r.URL.Path)
	w.Header().Set("WWW-Authenticate", `Basic realm="restricted", charset="UTF-8"`)
	WriteJsonError(w, http.StatusUnauthorized, "unauthorized")
}

func (app *application) rateLimitExceedResponse(w http.ResponseWriter, r *http.Request, retryAfter string) {
	app.logger.Warnw("rate limit exceeded", "path", r.URL.Path, "retryAfter", retryAfter)
	w.Header().Set("Retry-After", retryAfter)
	WriteJsonError(w, http.StatusTooManyRequests, "rate limit exceeded, retry after: "+retryAfter)

}
