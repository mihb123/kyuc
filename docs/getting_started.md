# Cài và dùng

```bash
git clone git@github.com:mihb123/kyuc.git ~/kyuc && cd ~/kyuc
scripts/ship.sh deploy     # build, cài ~/.local/bin/kyuc, đăng ký MCP + hướng dẫn cho agent, bật service
kyuc status
```

`kyuc install` làm 4 việc, chạy lại được nhiều lần; `kyuc uninstall` gỡ, giữ nguyên dữ liệu:

1. Tải `llama.cpp` + EmbeddingGemma 2 (~335 MB, kiểm sha256). Bỏ qua: `--no-model`.
2. Đăng ký MCP `kyuc` cho Claude, Codex, agy.
3. Thêm mục `KYUC` vào `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`.
4. Bật service `systemctl --user` tên `kyuc`. Bỏ qua: `--no-service`.

Lần đầu nạp toàn bộ lịch sử mất vài phút, tạo vector chạy nền thêm 1–2 giờ; trong lúc đó vẫn tìm được bằng từ khoá.

## Cấu hình `~/.config/kyuc/config.json`

| Khoá | Mặc định | Ý nghĩa |
|---|---|---|
| `keep_days` | `0` | Số ngày giữ phiên; `0` là giữ mãi. Xoá tay: `kyuc prune 365d`, `kyuc forget <phiên>` |
| `host` | hostname | Tên máy khi đồng bộ; đặt khác nhau nếu hai máy trùng hostname |
| `ignore` | `/tmp` | Thư mục không lưu |
| `redact_extra` | `[]` | Regex che thêm; đổi xong chạy `kyuc redact` để che lại dữ liệu cũ |
| `embedding` | `true` | Tắt thì chỉ tìm theo từ khoá |
| `threads` | `4` | Số luồng CPU cho embedding |
| `ask_command` | `claude -p …` | Lệnh nhận prompt qua stdin cho `kyuc ask` |

Đổi cấu hình xong: `systemctl --user restart kyuc`.

## Sao lưu

`kyuc export backup.jsonl.gz`, khôi phục bằng `kyuc import backup.jsonl.gz`.
