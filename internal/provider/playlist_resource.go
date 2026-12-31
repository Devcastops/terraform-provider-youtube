// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/youtube/v3"
)

type playlistClient struct{ api *youtube.Service }

func (c *playlistClient) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	var ok bool
	c.api, ok = req.ProviderData.(*youtube.Service)
	if !ok {
		resp.Diagnostics.AddError("Invalid provider data", "Expected a YouTube service client.")
	}
}
func (*playlistClient) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func missingPlaylistObject(err error) bool {
	var e *googleapi.Error
	return errors.As(err, &e) && e.Code == 404
}

type playlistResource struct{ playlistClient }
type playlistModel struct {
	ID          types.String `tfsdk:"id"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
	Privacy     types.String `tfsdk:"privacy_status"`
}

func NewPlaylistResource() resource.Resource { return &playlistResource{} }
func (*playlistResource) Metadata(_ context.Context, q resource.MetadataRequest, r *resource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_playlist"
}
func (*playlistResource) Schema(_ context.Context, _ resource.SchemaRequest, r *resource.SchemaResponse) {
	r.Schema = schema.Schema{MarkdownDescription: "A YouTube playlist owned by the authenticated channel.", Attributes: map[string]schema.Attribute{
		"id":             schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"title":          schema.StringAttribute{Required: true},
		"description":    schema.StringAttribute{Required: true},
		"privacy_status": schema.StringAttribute{Required: true, MarkdownDescription: "public, unlisted or private."},
	}}
}
func (m playlistModel) payload() *youtube.Playlist {
	return &youtube.Playlist{Id: m.ID.ValueString(), Snippet: &youtube.PlaylistSnippet{Title: m.Title.ValueString(), Description: m.Description.ValueString(), ForceSendFields: []string{"Description"}}, Status: &youtube.PlaylistStatus{PrivacyStatus: m.Privacy.ValueString()}}
}
func (p *playlistResource) Create(ctx context.Context, q resource.CreateRequest, r *resource.CreateResponse) {
	var m playlistModel
	r.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	if r.Diagnostics.HasError() {
		return
	}
	v, e := p.api.Playlists.Insert([]string{"snippet", "status"}, m.payload()).Context(ctx).Do()
	if e != nil {
		r.Diagnostics.AddError("Cannot create playlist", e.Error())
		return
	}
	m.ID = types.StringValue(v.Id)
	r.Diagnostics.Append(r.State.Set(ctx, &m)...)
}
func (p *playlistResource) Read(ctx context.Context, q resource.ReadRequest, r *resource.ReadResponse) {
	var m playlistModel
	r.Diagnostics.Append(q.State.Get(ctx, &m)...)
	if r.Diagnostics.HasError() {
		return
	}
	v, e := p.api.Playlists.List([]string{"snippet", "status"}).Id(m.ID.ValueString()).Context(ctx).Do()
	if missingPlaylistObject(e) || (e == nil && len(v.Items) == 0) {
		r.State.RemoveResource(ctx)
		return
	}
	if e != nil {
		r.Diagnostics.AddError("Cannot read playlist", e.Error())
		return
	}
	item := v.Items[0]
	if item.Snippet == nil || item.Status == nil {
		r.Diagnostics.AddError("Incomplete playlist response", "Expected snippet and status.")
		return
	}
	m.Title = types.StringValue(item.Snippet.Title)
	m.Description = types.StringValue(item.Snippet.Description)
	m.Privacy = types.StringValue(item.Status.PrivacyStatus)
	r.Diagnostics.Append(r.State.Set(ctx, &m)...)
}
func (p *playlistResource) Update(ctx context.Context, q resource.UpdateRequest, r *resource.UpdateResponse) {
	var m playlistModel
	r.Diagnostics.Append(q.Plan.Get(ctx, &m)...)
	if r.Diagnostics.HasError() {
		return
	}
	_, e := p.api.Playlists.Update([]string{"snippet", "status"}, m.payload()).Context(ctx).Do()
	if e != nil {
		r.Diagnostics.AddError("Cannot update playlist", e.Error())
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, &m)...)
}
func (p *playlistResource) Delete(ctx context.Context, q resource.DeleteRequest, r *resource.DeleteResponse) {
	var m playlistModel
	r.Diagnostics.Append(q.State.Get(ctx, &m)...)
	if r.Diagnostics.HasError() {
		return
	}
	if e := p.api.Playlists.Delete(m.ID.ValueString()).Context(ctx).Do(); e != nil && !missingPlaylistObject(e) {
		r.Diagnostics.AddError("Cannot delete playlist", e.Error())
	}
}
