# kyuc

[English](README.en.md) · Tiếng Việt

Lưu lại mọi đoạn chat giữa bạn và agent, giữa agent với agent (Claude Code, Codex, Antigravity `agy`), để tìm lại **đã quyết định gì, vì sao**. Chạy trên máy bạn, một file SQLite, không cần tài khoản.

```bash
curl -fsSL https://raw.githubusercontent.com/mihb123/kyuc/main/install.sh | sh
kyuc install          # kết nối Claude, Codex, agy và chạy nền
kyuc search "vì sao bỏ squash merge"
```

Hỗ trợ Linux amd64, arm64. Cập nhật bằng `kyuc update`. Đổi ngôn ngữ bằng `kyuc lang vi` hoặc `kyuc lang en`.

## Tính năng

- **Tự lưu** chat của mọi agent, kể cả lịch sử cũ, che secret trước khi ghi. [ingest](docs/feature/ingest.md)
- **Tìm kiếm** chat, commit và quyết định theo từ khoá và ngữ nghĩa, ưu tiên lời bạn; `kyuc find` tìm nhanh bằng Meilisearch; hợp với tiếng Việt, có bộ lọc trong câu tìm. [search](docs/feature/search.md)
- **Quyết định và blame:** ghi điều đã chốt; từ một dòng code xem lại bạn đã yêu cầu gì, agent đã quyết định gì. [decisions-blame](docs/feature/decisions-blame.md)
- **Giữa 2 commit:** một lệnh ra commit, file, quyết định, yêu cầu và phiên chat trong khoảng đó. [range](docs/feature/range.md)
- **Tiếp tục phiên cũ:** nói "tiếp tục session <id>", agent tự đọc trọn phiên đó, của agent nào cũng được. [agents](docs/feature/agents.md#tiếp-tục-một-phiên)
- **Trang web** trên máy bạn: hoạt động theo ngày, chọn 2 commit rồi xem trên trục thời gian, đọc lại phiên chat. [web](docs/feature/web.md)
- **Dự án** theo đường dẫn, gộp và đồng bộ giữa nhiều máy, giữ dữ liệu bao lâu tuỳ bạn. [projects-sync](docs/feature/projects-sync.md)
- **Agent tự dùng** qua MCP và skill `kyuc`, tự cài cho mọi agent. [agents](docs/feature/agents.md)

## Ví dụ

```bash
kyuc search --all '"tailscale" agent:claude after:3mo'
kyuc show claude:75ad04d0#112
kyuc show 75ad04d0 --format raw > phien.txt   # trọn một phiên, kèm kết quả tool
kyuc ask "đã chốt cách deploy thế nào?"       # gửi trích đoạn cho Claude để trả lời
kyuc decide "Hàng đợi" --choice "NATS" --why "đã có sẵn" --rejected "Redis: thêm một dịch vụ"
kyuc range v0.1.0..v0.2.0                     # mọi thứ giữa 2 commit
kyuc web                                      # xem trực quan trong trình duyệt
kyuc blame internal/store/store.go:40-60
kyuc project merge ~/shop server2:/var/www/shop && kyuc sync server2
kyuc login                                    # dùng chung lịch sử của mọi máy qua server của bạn
```

Mọi lệnh: `kyuc --help` hoặc [docs/cli.md](docs/cli.md).

## Quyền riêng tư

Dữ liệu nằm ở `~/.local/share/kyuc`. Chỉ các lệnh sau dùng mạng: `ask` (gửi trích đoạn cho Claude), `sync`, `login` và mọi lệnh sau khi đăng nhập ([server của bạn](docs/feature/server.md)), `update` và `model pull` (tải về). Secret được che theo mẫu nên có thể sót; xem [cách che](docs/feature/ingest.md#che-secret).

## Phát triển

Go thuần, không CGO; trang web dùng React, TypeScript (cần Node 24 để build). `make help` để xem lệnh. Tài liệu: [docs/index.md](docs/index.md), quy ước cho agent: [AGENTS.md](AGENTS.md).

## Giấy phép

[MIT](LICENSE)
