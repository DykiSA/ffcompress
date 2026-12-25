# FFCompress CLI

Cross-platform CLI for compressing multimedia files (image, video, audio) using FFmpeg, ported from the FFShare Android app.

## Page Contents

- [Requirements](#requirements)
- [Installation](#installation)
- [Release](#release)
- [Build](#build)
- [Usage](#usage)
    - [Single file](#single-file)
    - [Multiple files](#multiple-files)
    - [Directory](#directory)
    - [Flags](#flags)
- [Compression Strategy](#compression-strategy)
- [License](#license)

## Requirements

- `ffmpeg` and `ffprobe` must be installed and accessible in PATH
- Go 1.23+ (for building from source)

## Installation

There are 2 ways of how to get this tool.

1. Download the binary from the **Release** section and skip the **Build** section. 
2. Build the binary yourself, see **Build** section.

Ensure you have required dependencies above. No need to install Go if you are not meant to build the binary yourself.

See **Usage** section below for how to use the tool.

## Release

Go to release page [here](https://github.com/DykiSA/ffcompress/releases).

## Build

```bash
CGO_ENABLED=0 go build -o ./build/ffcompress .
```

The result is a single static binary (`ffcompress`) in `./build` folder with no external dependencies.

## Usage

If you build the binary yourself, enter the build folder first.

```bash
cd build
```

### Single file

```bash
ffcompress input.mp4
```

Output: `./compressed_input_YYYYMMDD_HHMMSS.mp4` (same directory as input)

### Multiple files

```bash
ffcompress input1.mp4 input2.mp4
```

Output: both files compressed in the same directory as the first input file

### Directory

```bash
ffcompress -o ./compressed-out ./my-media/
```

> **Note:** Flags must come before positional arguments (standard Go `flag` behavior).

Output: all supported media files in `./compressed-out`

### Flags

| Flag | Description | Default |
|------|-------------|---------|
| `-o`, `--output-dir` | Output directory for compressed files | Same directory as input files |

> **Note:** Flags must be specified before input files/directories. For example: `ffcompress -o /output /input`.

## Supported Formats

| Media type | Extensions (case-insensitive) |
|------------|------------------------------|
| Video | `.mp4`, `.mov`, `.mkv`, `.webm`, `.avi` |
| Image | `.jpg`, `.jpeg`, `.png`, `.gif`, `.webp` |
| Audio | `.mp3`, `.ogg`, `.aac`, `.wav`, `.opus` |

Output keeps the input's extension (e.g. `clip.MOV` → `compressed_clip_YYYYMMDD_HHMMSS.MOV`), so a `.mov` input stays a QuickTime MOV file re-encoded as H.264. Other files inside a directory input are skipped with a warning.

## Compression Strategy

The CLI mirrors the FFShare Android app's FFmpeg parameter generation:

1. **CRF (Constant Rate Factor)**: `-crf 23` (default) – quality-preserving rate control
2. **Preset**: `-preset medium` (default) – speed/quality trade-off
3. **Video codec**: `-c:v libx264` (default) – H.264 encoder
4. **Audio codec**: `-c:a copy` (default) – lossless stream copy
5. **Resolution scaling**: Only if source exceeds `maxVideoResolution` (1080) or `maxImageResolution` (2160)
6. **Max file size / bitrate**: When `videoMaxFileSize` (0 = disabled) is set, calculates max bitrate and limits video bitrate with VBV
7. **Pixel format**: `-vf format=yuv420p` for universal compatibility
8. **JPEG quality**: `-qscale:v 10` (default, 0-100 scale) for JPEG outputs

## License

Ported from FFShare (GPLv3). See the [ffshare repo](https://github.com/caydey/ffshare) for the original source.
