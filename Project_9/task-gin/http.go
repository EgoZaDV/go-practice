package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func positiveID(s string) (int64, bool) {
	id, err := strconv.ParseInt(s, 10, 64)
	return id, err == nil && id > 0
}

// Read exactly one JSON object, with a bounded body and strict field names.
func readJSON(c *gin.Context, dst any) bool {
	media, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || media != "application/json" {
		fail(c, http.StatusUnsupportedMediaType, "expected application/json")
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	err = dec.Decode(dst)
	if err == nil {
		if extra := dec.Decode(new(any)); extra != io.EOF {
			if extra == nil {
				err = errors.New("extra JSON value")
			} else {
				err = extra
			}
		}
	}
	if err != nil {
		var size *http.MaxBytesError
		if errors.As(err, &size) {
			fail(c, 413, "body too large")
		} else {
			fail(c, 400, "invalid JSON")
		}
		return false
	}
	if err := binding.Validator.ValidateStruct(dst); err != nil {
		fail(c, 400, "invalid fields")
		return false
	}
	return true
}

func validStatus(s string) bool { return s == "new" || s == "done" }

func cleanTitle(s string) string { return strings.TrimSpace(s) }

func baseRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) { fail(c, 404, "route not found") })
	r.NoMethod(func(c *gin.Context) { fail(c, 405, "method not allowed") })
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	return r
}
