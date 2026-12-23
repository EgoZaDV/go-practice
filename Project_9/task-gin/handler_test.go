package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	r := newRouter(newStore())
	const base = "/api/v1/tasks"
	const media = "application/json"
	request(t, r, "GET", "/health", "", "", 200)
	if w := request(t, r, "GET", base, "", "", 200); w.Body.String() != "[]" {
		t.Fatal(w.Body.String())
	}
	w := request(t, r, "POST", base, `{"title":"  Learn Gin  ","priority":2}`, media, 201)
	var task Task
	if err := json.Unmarshal(w.Body.Bytes(), &task); err != nil || task.ID != 1 || task.Title != "Learn Gin" || task.Status != "new" || task.Priority != 2 {
		t.Fatal(w.Body.String())
	}
	request(t, r, "GET", base+"/1", "", "", 200)
	request(t, r, "GET", base+"/0", "", "", 400)
	request(t, r, "GET", base+"/abc", "", "", 400)
	request(t, r, "GET", base+"/99", "", "", 404)
	if w := request(t, r, "GET", base+"?status=done", "", "", 200); w.Body.String() != "[]" {
		t.Fatal(w.Body.String())
	}
	request(t, r, "GET", base+"?status=new", "", "", 200)
	request(t, r, "GET", base+"?status=bad", "", "", 400)
	request(t, r, "PUT", base, "", "", 405)
	request(t, r, "GET", "/unknown", "", "", 404)
	request(t, r, "POST", base, "{}", "text/plain", 415)
	for _, body := range []string{`{}`, `null`, `{"title":" ","priority":2}`, `{"title":"a","priority":4}`, `{"title":"a","priority":2,"id":9}`, `{"title":"a","priority":2}{}`, `{"title":`} {
		request(t, r, "POST", base, body, media, 400)
	}
	request(t, r, "POST", base, `{"title":"`+strings.Repeat("a", 1<<20)+`","priority":2}`, media, 413)
	if len(rStoreList(t, request(t, r, "GET", base, "", "", 200).Body.Bytes())) != 1 {
		t.Fatal("invalid requests changed store")
	}
}
func rStoreList(t *testing.T, b []byte) []Task {
	t.Helper()
	var tasks []Task
	if err := json.Unmarshal(b, &tasks); err != nil {
		t.Fatal(err)
	}
	return tasks
}
