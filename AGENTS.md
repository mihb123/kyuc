# kyuc — quy ước cho agent

CLI Go lưu lịch sử chat và quyết định của mọi agent trên máy. Đọc [docs/architecture.md](docs/architecture.md) trước khi sửa.

## Quy trình mỗi yêu cầu (bắt buộc, tự làm không cần hỏi)

```bash
scripts/ship.sh new feat/<tên-ngắn>   # branch mới từ origin/main; đang ở branch khác main thì làm tiếp trên đó
scripts/ship.sh check                  # lint + test phần bị đổi
scripts/ship.sh pr "feat(search): ..." "type:feature,area:search" "Closes #3 ..." <file của mình…>
scripts/ship.sh merge                  # chờ CI xanh, rebase and merge, tự deploy
```

- Merge **luôn rebase and merge**, không squash, không merge commit. Mỗi commit một ý.
- Hai session cùng làm: chỉ đưa file của mình vào `ship.sh pr`; không commit, revert, stash thay đổi của session khác.
- CI đỏ thì sửa trên branch đó rồi `ship.sh merge` lại.

## Môi trường

- **`~/.local/bin/kyuc` + `~/.local/share/kyuc` + systemd `--user` `kyuc` là bản đang dùng thật.** Thử nghiệm thì đặt `KYUC_HOME` sang thư mục khác (`make dev`).
- `kyuc.db` giữ cả những phiên Claude Code đã tự xoá sau 30 ngày: không xoá, không `rm` để "nạp lại cho sạch".
- Deploy = cài binary mới và restart service; bản trước ở `~/.local/bin/kyuc.old`. Log: `journalctl --user -u kyuc`.

## Luật code

- Đổi schema: thêm file `internal/store/migrations/0000N_*.sql` mới, không sửa file đã merge.
- Mọi chữ đi vào DB phải qua `redact` (xem `ingest.convert`, `app.Decide`).
- Đọc log của agent, không bao giờ ghi vào thư mục của agent (trừ `kyuc install`).
- Đổi cách xếp hạng tìm kiếm: đo trước/sau, ghi số vào [docs/research/embedding-tieng-viet.md](docs/research/embedding-tieng-viet.md).
- Ranh giới package ở `test/arch/layout_test.go`.

## Issue

Lỗi ngoài phạm vi: `scripts/ship.sh issue "[bug] ..." "type:bug,area:<…>,P2" "<tái hiện, mong đợi, thực tế, file:dòng>"`. Area: ingest, search, store, sync, agents, cli, infra. Issue `status:needs-user` / `status:blocked`: không tự làm.
