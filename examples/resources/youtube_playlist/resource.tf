resource "youtube_playlist" "tutorials" {
  title          = "Tutorials"
  description    = "Getting started"
  privacy_status = "unlisted"
}

resource "youtube_playlist_item" "intro" {
  playlist_id = youtube_playlist.tutorials.id
  video_id    = "VIDEO_ID"
}
