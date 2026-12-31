// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

func TestPlaylistItemLifecycle(t *testing.T) {
	ctx := context.Background()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/youtube/v3/playlistItems" {
			t.Errorf("wrong endpoint %s", r.URL.Path)
		}
		if r.Method != "POST" && r.URL.Query().Get("id") != "membership" {
			t.Error("expected membership ID")
		}
		switch r.Method {
		case "POST":
			var data youtube.PlaylistItem
			if err := json.NewDecoder(r.Body).Decode(&data); err != nil || data.Snippet == nil || data.Snippet.ResourceId == nil || data.Snippet.PlaylistId != "list" || data.Snippet.ResourceId.VideoId != "video" {
				t.Error("invalid request body")
			}
			fmt.Fprint(w, `{"id":"membership"}`)
		case "GET":
			if calls == 2 {
				fmt.Fprint(w, `{"items":[{"id":"membership","snippet":{"playlistId":"list","resourceId":{"videoId":"video"}}}]}`)
			} else {
				fmt.Fprint(w, `{"items":[]}`)
			}
		case "DELETE":
			w.WriteHeader(204)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	defer srv.Close()
	api, err := youtube.NewService(ctx, option.WithoutAuthentication(), option.WithEndpoint(srv.URL+"/"))
	if err != nil {
		t.Fatal(err)
	}
	p := &playlistItemResource{playlistClient{api}}
	var schema resource.SchemaResponse
	p.Schema(ctx, resource.SchemaRequest{}, &schema)
	plan := tfsdk.Plan{Schema: schema.Schema}
	m := playlistItemModel{types.StringUnknown(), types.StringValue("list"), types.StringValue("video")}
	if d := plan.Set(ctx, &m); d.HasError() {
		t.Fatal(d)
	}
	c := resource.CreateResponse{State: tfsdk.State{Schema: schema.Schema}}
	p.Create(ctx, resource.CreateRequest{Plan: plan}, &c)
	if c.Diagnostics.HasError() {
		t.Fatal(c.Diagnostics)
	}
	read := resource.ReadResponse{State: c.State}
	p.Read(ctx, resource.ReadRequest{State: c.State}, &read)
	if read.Diagnostics.HasError() || !read.State.Raw.Equal(c.State.Raw) {
		t.Fatal(read.Diagnostics)
	}
	del := resource.DeleteResponse{}
	p.Delete(ctx, resource.DeleteRequest{State: c.State}, &del)
	if del.Diagnostics.HasError() {
		t.Fatal(del.Diagnostics)
	}
	p.Read(ctx, resource.ReadRequest{State: c.State}, &read)
	if read.Diagnostics.HasError() || !read.State.Raw.IsNull() || calls != 4 {
		t.Fatal("expected missing membership")
	}
}
func TestClearPlaylistDescription(t *testing.T) {
	m := playlistModel{types.StringValue("list"), types.StringValue("Title"), types.StringValue(""), types.StringValue("unlisted")}
	b, err := json.Marshal(m.payload())
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err = json.Unmarshal(b, &v); err != nil || v["snippet"].(map[string]any)["description"] != "" {
		t.Fatal(string(b))
	}
}
