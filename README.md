# kyuc

Lưu lại mọi đoạn chat giữa bạn và agent, giữa agent với agent (Claude Code, Codex, Antigravity `agy`), để tìm lại **đã quyết định gì, vì sao**. Chạy hoàn toàn trên máy, một file SQLite.

```bash
kyuc search "vì sao bỏ squash merge"        # từ khoá + ngữ nghĩa, trong dự án của thư mục hiện tại
kyuc search --all '"tailscale"'             # ngoặc kép = khớp nguyên cụm, mọi dự án
kyuc show claude:75ad04d0#112               # mở đoạn chat quanh kết quả
kyuc ask "đã chốt cách deploy thế nào?"      # trả lời kèm ref (gửi trích đoạn cho Claude)
kyuc decide "Hàng đợi" --choice "NATS" --why "đã có sẵn" --rejected "Redis: thêm một dịch vụ"
kyuc decisions
kyuc blame internal/store/store.go:40-60    # phiên chat nào sinh ra dòng này
kyuc sql "select agent, count(*) from sessions group by 1"
```

Gộp dự án và đồng bộ máy khác:

```bash
kyuc project                                 # danh sách, gợi ý gộp khi cùng git remote
kyuc project merge ~/amacsport may2:/var/www/amacsport
kyuc project split may2:/var/www/amacsport   # tách lại
kyuc sync may2                               # hai chiều qua ssh, máy kia cũng cần kyuc
```

Cài: [docs/getting_started.md](docs/getting_started.md). Tài liệu: [docs/index.md](docs/index.md).
