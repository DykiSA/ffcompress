package main

import "testing"

func TestDetectMediaType(t *testing.T) {
	cases := map[string]MediaType{
		"clip.mov":      MediaTypeVideo,
		"clip.MOV":      MediaTypeVideo,
		"clip.mp4":      MediaTypeVideo,
		"clip.mkv":      MediaTypeVideo,
		"clip.webm":     MediaTypeVideo,
		"clip.avi":      MediaTypeVideo,
		"photo.jpg":     MediaTypeImage,
		"photo.JPEG":    MediaTypeImage,
		"photo.png":     MediaTypeImage,
		"photo.gif":     MediaTypeImage,
		"photo.webp":    MediaTypeImage,
		"song.mp3":      MediaTypeAudio,
		"song.ogg":      MediaTypeAudio,
		"song.aac":      MediaTypeAudio,
		"song.wav":      MediaTypeAudio,
		"song.opus":     MediaTypeAudio,
		"notes.txt":     MediaTypeUnknown,
		"no-extension":  MediaTypeUnknown,
	}
	for path, want := range cases {
		if got := detectMediaType(path); got != want {
			t.Errorf("detectMediaType(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestDetermineOutputMediaType(t *testing.T) {
	cases := map[string]OutputMediaType{
		"clip.mov":   OutputMediaTypeMOV,
		"clip.MOV":   OutputMediaTypeMOV,
		"clip.mp4":   OutputMediaTypeMP4,
		"clip.mkv":   OutputMediaTypeMKV,
		"clip.webm":  OutputMediaTypeWEBM,
		"clip.avi":   OutputMediaTypeAVI,
		"photo.jpg":  OutputMediaTypeJPEG,
		"photo.jpeg": OutputMediaTypeJPEG,
		"photo.png":  OutputMediaTypePNG,
		"photo.gif":  OutputMediaTypeGIF,
		"photo.webp": OutputMediaTypeWEBP,
		"song.mp3":   OutputMediaTypeMP3,
		"song.ogg":   OutputMediaTypeOGG,
		"song.aac":   OutputMediaTypeAAC,
		"song.wav":   OutputMediaTypeWAV,
		"song.opus":  OutputMediaTypeOPUS,
	}
	for path, want := range cases {
		if got := determineOutputMediaType(MediaTypeUnknown, path); got != want {
			t.Errorf("determineOutputMediaType(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestMOVIsVideoOutput(t *testing.T) {
	if !isVideoOutput(OutputMediaTypeMOV) {
		t.Fatal("OutputMediaTypeMOV must be treated as a video output")
	}
}
