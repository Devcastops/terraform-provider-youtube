// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/api/youtube/v3"
)

type playlistItemResource struct{ playlistClient }
type playlistItemModel struct {
	ID       types.String `tfsdk:"id"`
	Playlist types.String `tfsdk:"playlist_id"`
	Video    types.String `tfsdk:"video_id"`
}

func NewPlaylistItemResource() resource.Resource { return &playlistItemResource{} }
func (*playlistItemResource) Metadata(_ context.Context, q resource.MetadataRequest, r *resource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_playlist_item"
}
func (*playlistItemResource) Schema(_ context.Context, _ resource.SchemaRequest, r *resource.SchemaResponse) {
	member := schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	r.Schema = schema.Schema{MarkdownDescription: "One playlist membership. Removing it leaves the video intact.", Attributes: map[string]schema.Attribute{
		"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "Playlist item ID, distinct from the video ID."},
		"playlist_id": member, "video_id": member,
	}}
}
func (p *playlistItemResource) Create(ctx context.Context, q resource.CreateRequest, r *resource.CreateResponse) {
	var m playlistItemModel
	r.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	if r.Diagnostics.HasError() {
		return
	}
	item := &youtube.PlaylistItem{Snippet: &youtube.PlaylistItemSnippet{PlaylistId: m.Playlist.ValueString(), ResourceId: &youtube.ResourceId{Kind: "youtube#video", VideoId: m.Video.ValueString()}}}
	v, e := p.api.PlaylistItems.Insert([]string{"snippet"}, item).Context(ctx).Do()
	if e != nil {
		r.Diagnostics.AddError("Cannot add playlist item", e.Error())
		return
	}
	m.ID = types.StringValue(v.Id)
	r.Diagnostics.Append(r.State.Set(ctx, &m)...)
}
func (p *playlistItemResource) Read(ctx context.Context, q resource.ReadRequest, r *resource.ReadResponse) {
	var m playlistItemModel
	r.Diagnostics.Append(q.State.Get(ctx, &m)...)
	if r.Diagnostics.HasError() {
		return
	}
	v, e := p.api.PlaylistItems.List([]string{"snippet"}).Id(m.ID.ValueString()).Context(ctx).Do()
	if missingPlaylistObject(e) || (e == nil && len(v.Items) == 0) {
		r.State.RemoveResource(ctx)
		return
	}
	if e != nil {
		r.Diagnostics.AddError("Cannot read playlist item", e.Error())
		return
	}
	s := v.Items[0].Snippet
	if s == nil || s.ResourceId == nil {
		r.Diagnostics.AddError("Incomplete playlist item", "Missing video reference.")
		return
	}
	m.Playlist = types.StringValue(s.PlaylistId)
	m.Video = types.StringValue(s.ResourceId.VideoId)
	r.Diagnostics.Append(r.State.Set(ctx, &m)...)
}
func (*playlistItemResource) Update(_ context.Context, _ resource.UpdateRequest, r *resource.UpdateResponse) {
	r.Diagnostics.AddError("Cannot update membership", "Changing either ID requires replacement.")
}
func (p *playlistItemResource) Delete(ctx context.Context, q resource.DeleteRequest, r *resource.DeleteResponse) {
	var m playlistItemModel
	r.Diagnostics.Append(q.State.Get(ctx, &m)...)
	if r.Diagnostics.HasError() {
		return
	}
	if e := p.api.PlaylistItems.Delete(m.ID.ValueString()).Context(ctx).Do(); e != nil && !missingPlaylistObject(e) {
		r.Diagnostics.AddError("Cannot remove playlist item", e.Error())
	}
}
