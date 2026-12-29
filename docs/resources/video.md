---
page_title: "youtube_video Resource - youtube"
subcategory: ""
description: |-
  Upload a video or manage the title and description of an imported video.
---

# youtube_video (Resource)

Use an OAuth token with write access to the intended YouTube channel.
Set the audience and synthetic media declarations to match your content.

```terraform
resource "youtube_video" "example" {
  source          = "example.mp4"
  title           = "Example"
  description     = "An example upload"
  category_id     = "1"
  made_for_kids   = false
  synthetic_media = true
  initial_privacy = "private"
}
```

Uploads default to private. YouTube may restrict publication for unaudited API projects.
Check YouTube Studio for processing and visibility. If an upload is interrupted,
check the channel before retrying. Import any video that already exists.

Only title and description are editable. Changes to the contents of the local file
do not trigger uploads. Use another resource to upload a new video.
Destroy removes tracking without deleting the remote video.

## Import

Configure title and description and omit all upload settings. Existing
configurations that specify the video ID remain supported.

```sh
terraform import youtube_video.example abcdefghijk
```

## Schema

### Required

- `title` (String) Video title.
- `description` (String) Video description.

### Optional

- `id` (String) Video ID. Omit for uploads.
- `source` (String) Local MP4 path, required for uploads.
- `category_id` (String) Category ID, required for uploads.
- `made_for_kids` (Boolean) Audience declaration, required for uploads.
- `synthetic_media` (Boolean) Synthetic media declaration, required for uploads.
- `initial_privacy` (String) Upload visibility. One of private, unlisted or public.

### Read-Only

- `res` (String) Video snippet.
