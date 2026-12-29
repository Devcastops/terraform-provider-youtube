// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"google.golang.org/api/googleapi"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"google.golang.org/api/youtube/v3"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &VideoResource{}
var _ resource.ResourceWithImportState = &VideoResource{}

func NewVideoResource() resource.Resource {
	return &VideoResource{}
}

// VideoResource defines the resource implementation.
type VideoResource struct {
	client *youtube.Service
}

// VideoResourceModel describes the resource data model.
type VideoResourceModel struct {
	Source      types.String `tfsdk:"source"`
	Privacy     types.String `tfsdk:"initial_privacy"`
	Category    types.String `tfsdk:"category_id"`
	Kids        types.Bool   `tfsdk:"made_for_kids"`
	Synthetic   types.Bool   `tfsdk:"synthetic_media"`
	Id          types.String `tfsdk:"id"`
	Res         types.String `tfsdk:"res"`
	Title       types.String `tfsdk:"title"`
	Description types.String `tfsdk:"description"`
}

func (d *VideoResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_video"
}

func (d *VideoResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language video.
		MarkdownDescription: "Video resource",

		Attributes: map[string]schema.Attribute{
			"id":              schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Video ID. Omit for uploads.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"source":          schema.StringAttribute{Optional: true, MarkdownDescription: "Local MP4 path for a new upload."},
			"initial_privacy": schema.StringAttribute{Optional: true, MarkdownDescription: "Upload visibility (private by default, unlisted or public)."},
			"category_id":     schema.StringAttribute{Optional: true, MarkdownDescription: "Video category ID for uploads."},
			"made_for_kids":   schema.BoolAttribute{Optional: true, MarkdownDescription: "Audience declaration for uploads."},
			"synthetic_media": schema.BoolAttribute{Optional: true, MarkdownDescription: "Synthetic media declaration for uploads."},
			"title": schema.StringAttribute{
				MarkdownDescription: "Title of the youtube video",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the youtube video",
				Required:            true,
			},
			"res": schema.StringAttribute{
				MarkdownDescription: "test for what gets returned",
				Computed:            true,
			},
		},
	}
}

func (d *VideoResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*youtube.Service)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *http.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = client
}

func (d *VideoResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {

	var data VideoResourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	call := d.client.Videos.List([]string{
		"contentDetails",
		// "fileDetails",
		"id",
		"liveStreamingDetails",
		"localizations",
		// "paidProductPlacementDetails",
		"player",
		// "processingDetails",
		"recordingDetails",
		"snippet",
		"statistics",
		"status",
		// "suggestions",
		"topicDetails",
	}).Id(data.Id.ValueString())

	response, err := call.Context(ctx).Do()
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to get Video",
			err.Error(),
		)
		return
	}
	if len(response.Items) < 1 || response.Items[0].Snippet == nil {
		resp.Diagnostics.AddError(
			"Unable to get Video",
			"no videos found for ID",
		)
		return
	}
	data.Res = types.StringValue(fmt.Sprintf("%+v", response.Items[0].Snippet))
	data.Title = types.StringValue(response.Items[0].Snippet.Title)
	data.Description = types.StringValue(response.Items[0].Snippet.Description)
	// Write logs using the tflog package
	// Documentation: https://terraform.io/plugin/log
	tflog.Trace(ctx, "read a resource")

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Create implements resource.Resource.
func (d *VideoResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VideoResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !data.Id.IsUnknown() && !data.Id.IsNull() {
		resp.Diagnostics.AddError("Existing video ID", "Import existing videos instead of creating them.")
		return
	}
	v, err := d.upload(ctx, data)
	if err != nil {
		resp.Diagnostics.AddError("Unable to upload video", err.Error())
		return
	}
	data.Id = types.StringValue(v.Id)
	data.Res = types.StringValue(fmt.Sprintf("%+v", v.Snippet))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *VideoResource) upload(ctx context.Context, data VideoResourceModel) (*youtube.Video, error) {
	privacy := data.Privacy.ValueString()
	if data.Privacy.IsNull() {
		privacy = "private"
	}
	if privacy != "private" && privacy != "public" && privacy != "unlisted" {
		return nil, fmt.Errorf("initial_privacy must be private, unlisted or public")
	}
	if data.Source.ValueString() == "" || data.Category.ValueString() == "" || data.Kids.IsNull() || data.Synthetic.IsNull() {
		return nil, fmt.Errorf("new videos require source, category_id, made_for_kids and synthetic_media")
	}
	f, err := os.Open(data.Source.ValueString())
	if err != nil {
		return nil, fmt.Errorf("cannot open source MP4")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, fmt.Errorf("expected a nonempty source file")
	}
	body := &youtube.Video{
		Snippet: &youtube.VideoSnippet{Title: data.Title.ValueString(), Description: data.Description.ValueString(), CategoryId: data.Category.ValueString()},
		Status:  &youtube.VideoStatus{PrivacyStatus: privacy, SelfDeclaredMadeForKids: data.Kids.ValueBool(), ContainsSyntheticMedia: data.Synthetic.ValueBool(), ForceSendFields: []string{"SelfDeclaredMadeForKids", "ContainsSyntheticMedia"}},
	}
	v, err := d.client.Videos.Insert([]string{"snippet", "status"}, body).Media(f, googleapi.ContentType("video/mp4")).Context(ctx).Do()
	if err != nil || v.Id == "" {
		return nil, fmt.Errorf("upload not confirmed. Check the channel before retrying to avoid duplicates")
	}
	return v, nil
}

func (d *VideoResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var old, next VideoResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &next)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !old.Id.Equal(next.Id) || !old.Source.Equal(next.Source) || !old.Privacy.Equal(next.Privacy) || !old.Kids.Equal(next.Kids) || !old.Synthetic.Equal(next.Synthetic) || !old.Category.Equal(next.Category) {
		resp.Diagnostics.AddError("Upload settings cannot be changed", "Only title and description can be edited. Import a different ID or use a separate resource for a new upload.")
	}
}

// Delete implements resource.Resource.
func (d *VideoResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}

// Update implements resource.Resource.
func (d *VideoResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data VideoResourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	v, err := d.edit(ctx, data)
	if err != nil {
		resp.Diagnostics.AddError("Unable to update video", err.Error())
		return
	}
	data.Res = types.StringValue(fmt.Sprintf("%+v", v.Snippet))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *VideoResource) edit(ctx context.Context, data VideoResourceModel) (*youtube.Video, error) {
	id := data.Id.ValueString()
	res, err := d.client.Videos.List([]string{"snippet"}).Id(id).Context(ctx).Do()
	if err != nil || len(res.Items) != 1 || res.Items[0].Snippet == nil {
		return nil, fmt.Errorf("cannot read existing video metadata")
	}
	s := res.Items[0].Snippet
	body := &youtube.Video{Id: id, Snippet: &youtube.VideoSnippet{
		Title: data.Title.ValueString(), Description: data.Description.ValueString(), ForceSendFields: []string{"Description"},
		CategoryId: s.CategoryId, Tags: s.Tags, DefaultLanguage: s.DefaultLanguage, DefaultAudioLanguage: s.DefaultAudioLanguage,
	}}
	return d.client.Videos.Update([]string{"snippet"}, body).Context(ctx).Do()
}

// ImportState implements resource.ResourceWithImportState.
func (d *VideoResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
