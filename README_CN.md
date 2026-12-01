# NexusGate

**搜索你的视频素材库，直接找到镜头和时间码。**

[English](README.md) · [快速开始](#快速开始) · [本地模型](docs/v1.5/inference.md) · [MCP 接入](plugins/claude/README.md)

NexusGate 为硬盘和 NAS 上的视频建立镜头级索引。你可以按画面描述、说过的话，
或者一张参考图找素材，直接预览命中的时间段。

它以自托管 Hub 运行，提供浏览器界面、命令行、HTTP API 和只读 MCP 服务。
**原始素材保持原位、只读访问**；数据库、缩略图和代理片保存在独立的数据目录。

> **当前处于 Alpha 阶段**，面向本机或可信内网使用。
> 模型能力需要单独配置；默认 Docker 镜像不包含模型权重和本地推理运行环境。

## 可以做什么

| 需求 | 使用方式 |
| --- | --- |
| 按内容找镜头 | 检索已索引的镜头描述、转录稿和元数据，返回来源及起止时间。 |
| 用参考图找镜头 | 上传图片，检索已索引的视觉向量。需要开启视觉索引并配置推理环境。 |
| 找到说过某句话的位置 | 检索带时间戳的转录稿，定位对应片段。需要配置语音识别（ASR）。 |
| 浏览大量素材 | 使用缩略图、代理片、元数据筛选、收藏夹和保存的视图。 |
| 让 AI 助手检索 | 通过 MCP 获取镜头、时间线、素材详情和转录稿。 |
| 把处理放到另一台机器 | 将 Worker 配对到 Hub，执行转码及明确授权的推理任务。 |

例如，按画面描述搜索后，可以得到这样的定位结果（格式示意，非实测成绩）：

```text
搜索：日落时的海岸线

旅行/DJI_0284.MP4     00:12–00:24
空镜/A001_C007.mov    01:47–02:03
```

检索得分用于排序，不等于确定性。结构化检索还会给出 `confirmed`（已确认）、
`possible`（可能）、`unknown`（未知）等证据状态。

## 组件与数据流

![NexusGate 组件与数据流：只读素材、Hub 处理与存储、可选 Worker 和模型，以及检索入口](docs/images/architecture-cn.svg)

## 模型与隐私

Hub 和索引运行在你自己的设备上。**数据是否发送到外部，取决于你启用的模型服务。**
云端服务可能接收任务所需的视频片段、抽帧、音频或文本。如果这些数据必须留在自有
设备上，请使用本地模型服务和本地推理环境。

| 配置方式 | 可用能力 |
| --- | --- |
| 不配置模型服务 | 文件扫描、元数据、缩略图、代理片和素材浏览。依赖模型的分析任务需要配好对应服务后才能完成。 |
| 配置模型服务 | 按启用的能力提供语音转写、画面描述、文本向量等；支持本地端点和云端服务。 |
| 配置可选的本地推理 | 为以图搜镜头生成视觉向量，并支持音频向量、声音事件和说话人分离。需安装运行环境与对应权重，再逐项开启。 |

模型服务在 `/providers` 页面配置。本地模型的安装步骤、支持范围及运行要求见
[本地推理指南](docs/v1.5/inference.md)和[模型矩阵](docs/v1.5/model-matrix.md)。
本地推理任务默认关闭。

## 快速开始

### Docker Compose

需要 Git 和带 Compose v2 的 Docker。以下命令使用 POSIX shell；Windows 用户可在
已启用 Docker Desktop 集成的 WSL 中执行。

建议先选一个小目录，确认处理耗时和模型费用，再索引整个素材库。

```bash
git clone https://github.com/evjohn-icu/nexusgate.git
cd nexusgate

# 后续 Compose 命令也需要这个变量，请在同一个 shell 中执行。
export NEXUSGATE_MEDIA_ROOT="/你的/素材目录绝对路径"
docker compose up -d --build hub
```

构建过程包含 FFmpeg、ffprobe 和 ExifTool。素材以只读方式挂载到容器内的
`/media/library`；Hub 数据持久保存在 `nexusgate-data` Docker 卷中。
默认端口仅供 Docker 宿主机本机访问。

1. 在宿主机打开 **[https://127.0.0.1:8787](https://127.0.0.1:8787)**。
   Hub 首次启动会生成自签证书；浏览器信任该证书前会显示证书警告。
2. 在本机读取管理员令牌，并在浏览器提示管理员登录时输入：

   ```bash
   docker compose exec hub cat /var/lib/nexusgate/admin-token
   ```

3. 打开 `/providers`，配置需要的视频理解、语音识别等能力。
   以图搜镜头还需要完成[可选的推理配置](docs/v1.5/inference.md)。
4. 打开 `/library-roots`，添加 **`/media/library`** 并发起扫描。
   这里填写容器内路径，而非宿主机路径。
5. 在 `/progress` 查看处理进度，随后回到首页（`/`）浏览和搜索。
   对应索引任务完成后，相关内容才可检索。

扫描也会启动队列处理。首次处理需要读取原片、生成代理片，大库可能花费较长时间并
占用较多缓存空间。后续扫描会跳过大小和修改时间均未变化的文件的指纹计算。

停止 Hub 并保留数据：

```bash
docker compose down
```

### 从源码运行

需要 [go.mod](go.mod) 指定的 Go 工具链，以及 `PATH` 中可用的 `ffmpeg` 和
`ffprobe`。ExifTool 可选，用于补充拍摄元数据。
以下命令在已克隆的仓库中执行，使用 POSIX shell：

```bash
go build -o nexusgate ./cmd/nexusgate
export NEXUSGATE_DATA_DIR="$PWD/.nexusgate-data"

./nexusgate doctor
./nexusgate serve
```

打开相同的 HTTPS 地址，按上面的浏览器步骤操作。管理员令牌位于
`$NEXUSGATE_DATA_DIR/admin-token`；添加素材目录时，填写本机或已挂载 NAS 的
实际路径。扫描前先解决 `doctor` 报告的必要检查项。

命令行也支持 `root add`、`root list` 和 `root scan`。
不需要独立数据库服务或前端构建。

## 接入 AI 助手

构建 `nexusgate-mcp` 后，按 [Claude Code 插件说明](plugins/claude/README.md)
或 [MCP 配置示例](skills/nexusgate/mcp/.mcp.json.example)连接 Hub。
使用 HTTPS 时，需要配置 Hub 启动日志中打印的证书指纹。

MCP 提供六个只读工具：`inspect_library`、`search_shots`、`get_shot`、
`get_asset`、`get_timeline` 和 `get_transcript`。
独立的 [Agent Skill](skills/nexusgate/SKILL.md) 通过 HTTP API 支持素材调研和方案
起草；方案审批由管理员完成。

给助手使用 `agent-token`，由 Hub 管理员保管具有管理和写入权限的 `admin-token`。
两者均保存在 Hub 数据目录中。

## 文档

| 主题 | 入口 |
| --- | --- |
| 本地模型、安装与推理 Worker | [推理运维](docs/v1.5/inference.md) · [模型矩阵](docs/v1.5/model-matrix.md) |
| NAS 和网络共享 | [挂载指南](docs/v0.20-nas-mounting.md) |
| Docker、GPU 和 Unraid | [GPU 部署](docs/v0.19-gpu-docker-unraid.md) · [Unraid](deploy/unraid/README.md) |
| 检索排序与证据 | [搜索架构](docs/search-architecture.md) |
| AI 助手集成 | [Claude Code 插件](plugins/claude/README.md) · [MCP 使用](skills/nexusgate/references/mcp-usage.md) |
| 变更记录 | [Changelog](CHANGELOG.md) |
| 参与开发 | [贡献指南](CONTRIBUTING.md) |

## 许可

[Apache-2.0](LICENSE)。第三方组件及各模型分别适用其对应许可，见
[第三方声明](THIRD-PARTY-LICENSES)和模型文档。
