# Cài đặt, cấu hình, phát hành

## Cài

```bash
curl -fsSL https://raw.githubusercontent.com/mihb123/kyuc/main/install.sh | sh
kyuc install
kyuc status
```

Server: chạy thêm `sudo loginctl enable-linger "$USER"` để kyuc không dừng khi thoát ssh. Máy arm64 cài kyuc từ trước khi có embedding cho arm64: `kyuc update && kyuc model pull`.

Các bước của `kyuc install`: [feature/agents.md](feature/agents.md). Lần đầu nạp toàn bộ lịch sử mất vài phút.

Kiểm nguồn gốc gói (tuỳ chọn): `gh attestation verify kyuc_linux_amd64.tar.gz -R mihb123/kyuc`.

## Vận hành

| Lệnh | Việc |
|---|---|
| `kyuc update` | Lên bản mới nhất |
| `cp ~/.local/bin/kyuc.old ~/.local/bin/kyuc.tmp && mv ~/.local/bin/kyuc.tmp ~/.local/bin/kyuc && systemctl --user restart kyuc` | Quay lại bản trước |
| `journalctl --user -u kyuc` | Log |
| `kyuc export backup.jsonl.gz` | Sao lưu; khôi phục bằng `kyuc import backup.jsonl.gz` |

Bản mới có thêm migration thì bản cũ không mở được database: sao lưu trước khi quay lại.

## Cấu hình `~/.config/kyuc/config.json`

| Khoá | Mặc định | Ý nghĩa |
|---|---|---|
| `keep_days` | `0` | Số ngày giữ phiên; `0` là giữ mãi |
| `host` | hostname | Tên máy khi đồng bộ |
| `ignore` | `[]` | Thư mục không lưu, ngoài `/tmp` |
| `redact_extra` | `[]` | Regex che thêm; đổi xong chạy `kyuc redact` |
| `embedding` | `true` | Tắt thì chỉ tìm theo từ khoá |
| `meilisearch` | `true` | Tắt thì không tải, không chạy Meilisearch; `kyuc find` dùng SQLite |
| `threads` | `2` | Số luồng CPU cho embedding |
| `gpu` | `false` | Dùng model GPU trên máy này; đổi bằng `kyuc model gpu on` hoặc `off` |
| `central` | trống | Địa chỉ [server trung tâm](feature/server.md); ghi bởi `kyuc login` |
| `auto_push` | `true` | Tự đẩy phần mới lên server trung tâm |
| `server` | trống | Cổng và tài khoản được phép khi máy này là server; ghi bởi `kyuc server on` |
| `lang` | ghi khi `kyuc install` | `vi` hoặc `en`; đổi bằng `kyuc lang`, xem [i18n](feature/i18n.md) |
| `ask_command` | `claude -p …` | Lệnh nhận prompt qua stdin cho `kyuc ask` |

Đổi xong: `systemctl --user restart kyuc`.

| Biến môi trường | Ý nghĩa |
|---|---|
| `KYUC_HOME` | Đổi chỗ để database, cấu hình, model; dùng khi thử nghiệm |
| `KYUC_LANG` | `vi` hoặc `en`, thắng cấu hình |
| `KYUC_SSH` | Lệnh thay cho `ssh` khi đồng bộ |

## Phát triển

```bash
git clone https://github.com/mihb123/kyuc && cd kyuc
make test lint build
make dev      # chạy nền với dữ liệu thử ở ~/.cache/kyuc-dev
```

## Phát hành

```mermaid
flowchart LR
  P["PR"] -->|"lint, test, build, giao diện"| C["CI trên GitHub"]
  C -->|"rebase and merge"| M["main"]
  M -->|"release.yml"| R["GitHub Release"]
  R -->|"install.sh, kyuc update"| U["máy người dùng"]
```

- Phiên bản tính từ tiêu đề commit (`scripts/version.sh`): `feat` tăng số giữa; `fix`, `perf`, `refactor`, `build` tăng số cuối; loại khác không phát hành.
- `scripts/package.sh` build giao diện rồi build Linux amd64, arm64 kèm `checksums.txt`. Mỗi gói có chứng thực nguồn gốc của GitHub.
- Merge không cài gì lên máy người phát triển.
