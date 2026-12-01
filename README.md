# NexusGate

**Search your video library. Find the shot and its timecode.**

[中文](README_CN.md) · [Quick start](#quick-start) · [Local models](docs/v1.5/inference.md) · [MCP integration](plugins/claude/README.md)

NexusGate indexes footage on your disks and NAS so you can find individual
shots by description, spoken words, or a reference image. Preview the matching
interval without scrubbing through the entire source file.

It runs as a self-hosted Hub with a browser UI, CLI, HTTP API, and read-only
MCP server. Source files stay in place and are read-only; the database,
thumbnails, and proxies live in a separate data directory.

> **Alpha software.** Intended for a local machine or trusted LAN.
> Model features require configuration; the default Docker image does not
> include model weights or a local inference runtime.

## What you can do

| Task | How it works |
| --- | --- |
| Find a scene | Search indexed shot descriptions, transcripts, and metadata; results include source identity and start/end times. |
| Find a similar shot | Upload a reference image and search indexed visual embeddings. Requires visual indexing and a configured inference runtime. |
| Find something said | Search timestamped transcripts and jump to the matching interval. Requires ASR. |
| Browse a large library | Use thumbnails, playback proxies, metadata filters, collections, and saved views. |
| Search from an assistant | Connect an MCP client to retrieve shots, timelines, asset details, and transcripts. |
| Process on another machine | Pair Workers to the Hub for transcoding and explicitly granted inference tasks. |

For example, a description query can return intervals like these
(illustrative output, not a benchmark):

```text
Query: "coastline at sunset"

travel/DJI_0284.MP4     00:12–00:24
b-roll/A001_C007.mov    01:47–02:03
```

Search scores indicate ranking, not certainty. Structured search also reports
evidence states such as `confirmed`, `possible`, and `unknown`.

## Components and data flow

![NexusGate components and data flow: read-only footage, Hub processing and storage, optional Workers and models, and search clients](docs/images/architecture.svg)

## Models and privacy

The Hub and index run on your infrastructure. **What leaves your machine
depends on the providers you enable.** A cloud provider may receive video
samples, frames, audio, or text for its task. Use local providers and a local
inference runtime when media-derived data must stay on your own machines.

| Setup | Available capabilities |
| --- | --- |
| No model provider | File scanning, metadata, thumbnails, proxies, and library browsing. Model-dependent analysis jobs cannot complete until their providers are configured. |
| Configured providers | Transcription, visual descriptions, and text embeddings according to the capabilities you enable. Local endpoints and cloud services are supported. |
| Optional local inference | Visual embeddings for reference-image search, audio embeddings, sound events, and diarization. Install the runtime and relevant weights, then enable each operation. |

Configure providers at `/providers`. See the [local inference guide](docs/v1.5/inference.md)
and [model matrix](docs/v1.5/model-matrix.md) for supported models and runtime
requirements. Local inference operations are off by default.

## Quick start

### Docker Compose

Requires Git and Docker with Compose v2. These commands use a POSIX shell;
on Windows, run them in WSL with Docker Desktop integration enabled.

Start with a small folder to check processing time and provider costs before
indexing an entire library.

```bash
git clone https://github.com/evjohn-icu/nexusgate.git
cd nexusgate

# Keep this variable set for subsequent Compose commands in this shell.
export NEXUSGATE_MEDIA_ROOT="/absolute/path/to/footage"
docker compose up -d --build hub
```

The build includes FFmpeg, ffprobe, and ExifTool. Your footage is mounted
read-only at `/media/library`; Hub state persists in the `nexusgate-data`
Docker volume. The default port binding is local to the Docker host.

1. Open **[https://127.0.0.1:8787](https://127.0.0.1:8787)** on that host.
   The Hub generates a self-signed certificate on first start; your browser
   will show a certificate warning until you trust it.
2. Retrieve the administrator token locally and enter it in the browser's
   administrator sign-in when prompted:

   ```bash
   docker compose exec hub cat /var/lib/nexusgate/admin-token
   ```

3. Open `/providers` and configure the capabilities you need, such as video
   analysis and ASR. Reference-image search additionally requires the
   [optional inference setup](docs/v1.5/inference.md).
4. Open `/library-roots`, add **`/media/library`**, and start a scan. Use the
   container path here, rather than your host path.
5. Follow processing at `/progress`, then browse and search on the home page (`/`).
   Search content becomes available as the relevant indexing jobs finish.

A scan also starts processing the queued work. The first pass reads source
files and generates proxies, so a large library can take substantial time and
disk space. Later scans skip fingerprinting files whose size and modification
time have not changed.

To stop the Hub while keeping its data:

```bash
docker compose down
```

### Build from source

Requires the Go toolchain specified by [go.mod](go.mod), plus `ffmpeg` and
`ffprobe` on `PATH`. ExifTool is optional and adds capture metadata.
The following commands assume a POSIX shell and a clone of this repository:

```bash
go build -o nexusgate ./cmd/nexusgate
export NEXUSGATE_DATA_DIR="$PWD/.nexusgate-data"

./nexusgate doctor
./nexusgate serve
```

Open the same HTTPS address and follow the browser steps above. The admin
token is at `$NEXUSGATE_DATA_DIR/admin-token`; when adding a library root, use
the actual local or mounted NAS path. Resolve required checks reported by
`doctor` before scanning.

The CLI also supports `root add`, `root list`, and `root scan`.
No separate database server or frontend build is required.

## Use with an assistant

Build `nexusgate-mcp` and connect it to your Hub using the
[Claude Code plugin instructions](plugins/claude/README.md) or the
[MCP configuration example](skills/nexusgate/mcp/.mcp.json.example).
HTTPS connections require the Hub certificate fingerprint printed at startup.

The six MCP tools are read-only: `inspect_library`, `search_shots`, `get_shot`,
`get_asset`, `get_timeline`, and `get_transcript`. The separate
[Agent Skill](skills/nexusgate/SKILL.md) supports editorial research and plan
drafting through the HTTP API; plan approval stays with the administrator.

Use `agent-token` for assistants. Keep `admin-token` with the Hub administrator;
it grants management and write access. Both are stored in the Hub data directory.

## Documentation

| Topic | Guide |
| --- | --- |
| Local models, installation, and inference Workers | [Inference operations](docs/v1.5/inference.md) · [Model matrix](docs/v1.5/model-matrix.md) |
| NAS and network shares | [Mounting guide](docs/v0.20-nas-mounting.md) |
| Docker, GPU, and Unraid | [GPU deployment](docs/v0.19-gpu-docker-unraid.md) · [Unraid](deploy/unraid/README.md) |
| Search ranking and evidence | [Search architecture](docs/search-architecture.md) |
| Assistant integration | [Claude Code plugin](plugins/claude/README.md) · [MCP usage](skills/nexusgate/references/mcp-usage.md) |
| Changes | [Changelog](CHANGELOG.md) |
| Development | [Contributing](CONTRIBUTING.md) |

## License

[Apache-2.0](LICENSE).
[Third-party notices](THIRD-PARTY-LICENSES) and individual model licenses apply
to their respective components.
