// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

func videoServer(t *testing.T, h http.HandlerFunc) *VideoResource {
	t.Helper()
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	svc, err := youtube.NewService(context.Background(), option.WithEndpoint(server.URL+"/"), option.WithoutAuthentication())
	if err != nil {
		t.Fatal(err)
	}
	return &VideoResource{client: svc}
}

func TestVideoUpload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "example.mp4")
	if err := os.WriteFile(path, []byte("sample video"), 0600); err != nil {
		t.Fatal(err)
	}
	d := videoServer(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.Method != "POST" {
			t.Error("expected insert")
		}
		for _, want := range []string{"sample video", `"privacyStatus":"private"`, `"selfDeclaredMadeForKids":false`, `"containsSyntheticMedia":true`, `"categoryId":"1"`} {
			if !strings.Contains(string(b), want) {
				t.Errorf("missing %s", want)
			}
		}
		io.WriteString(w, `{"id":"abcdefghijk","snippet":{"title":"Example"}}`)
	})
	data := VideoResourceModel{Source: types.StringValue(path), Category: types.StringValue("1"), Title: types.StringValue("Example"), Kids: types.BoolValue(false), Synthetic: types.BoolValue(true)}
	v, err := d.upload(context.Background(), data)
	if err != nil || v.Id != "abcdefghijk" {
		t.Fatal(err)
	}
	data.Kids = types.BoolNull()
	if _, err = d.upload(context.Background(), data); err == nil {
		t.Fatal("expected missing declaration error")
	}
}

func TestEditSnippet(t *testing.T) {
	d := videoServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			io.WriteString(w, `{"items":[{"id":"abcdefghijk","snippet":{"categoryId":"1","tags":["example"],"defaultLanguage":"en","description":"Before"}}]}`)
		case "PUT":
			var v youtube.Video
			b, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(b, &v); err != nil {
				t.Error(err)
				return
			}
			if v.Status != nil || v.Snippet == nil || v.Snippet.Title != "New" || v.Snippet.DefaultLanguage != "en" || v.Snippet.CategoryId != "1" || strings.Join(v.Snippet.Tags, ",") != "example" || !strings.Contains(string(b), `"description":""`) {
				t.Error("unexpected metadata")
			}
			w.Write(b)
		default:
			t.Error("unexpected method")
		}
	})
	v, err := d.edit(context.Background(), VideoResourceModel{Id: types.StringValue("abcdefghijk"), Title: types.StringValue("New"), Description: types.StringValue("")})
	if err != nil || v.Id != "abcdefghijk" {
		t.Fatal(err)
	}
}
