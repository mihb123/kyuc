# kyuc — quy ước cho agent

CLI Go lưu lịch sử chat và quyết định của mọi agent trên máy. Đọc [docs/architecture.md](docs/architecture.md) trước khi sửa; tra file theo tính năng ở [docs/index.md](docs/index.md).

## Quy trình mỗi yêu cầu (bắt buộc, tự làm không cần hỏi)

```bash
scripts/ship.sh new feat/<tên-ngắn>   # branch mới từ origin/main; đang ở branch khác main thì làm tiếp trên đó
scripts/ship.sh check                  # lint + test phần bị đổi
scripts/ship.sh pr "feat(search): ..." "type:feature,area:search" "Closes #3 ..." <file của mình…>
scripts/ship.sh merge                  # chờ CI xanh, rebase and merge, chờ GitHub Actions phát hành
```

- Merge **luôn rebase and merge**, không squash, không merge commit. Mỗi commit một ý.
- Tiêu đề commit quyết định phiên bản: `feat` tăng số giữa; `fix`, `perf`, `refactor`, `build` tăng số cuối; loại khác không phát hành.
- Hai session cùng làm: chỉ đưa file của mình vào `ship.sh pr`; không commit, revert, stash thay đổi của session khác.
- CI đỏ thì sửa trên branch đó rồi `ship.sh merge` lại.
- Merge và deploy không hỏi lại: phát hành xong thì tự chạy `kyuc update` trên server trung tâm trước, rồi máy này, và kiểm bằng `kyuc status`.

## Môi trường

- **Repo công khai.** Không đưa vào code, docs, commit, PR: đoạn chat thật, tên khách hàng, hostname, đường dẫn riêng, secret, tên thật, email. Commit bằng email `…@users.noreply.github.com` (`git config user.email`). CI chỉ chạy trên runner của GitHub, không dùng máy cá nhân.
- **Phát hành ở GitHub Releases, không deploy lên máy này.** Bản đang dùng (`~/.local/bin/kyuc`, `~/.local/share/kyuc`, service `kyuc`) chỉ lên bản mới bằng `kyuc update`. Thử nghiệm thì đặt `KYUC_HOME` sang thư mục khác (`make dev`).
- `kyuc.db` giữ cả những phiên Claude Code đã tự xoá sau 30 ngày: không xoá, không `rm` để "nạp lại cho sạch".

## Luật code

- Đổi schema: thêm file `internal/store/migrations/0000N_*.sql` mới, không sửa file đã merge.
- Mọi chữ đi vào DB phải qua `redact` (xem `ingest.convert`, `app.Decide`).
- Đọc log của agent, không bao giờ ghi vào thư mục của agent (trừ `kyuc install`).
- Đổi cách xếp hạng tìm kiếm: đo trước/sau, ghi số vào [docs/research/embedding-tieng-viet.md](docs/research/embedding-tieng-viet.md).
- Ranh giới package ở `test/arch/layout_test.go`.
- Chữ hiện cho người dùng hoặc agent phải có cả tiếng Việt và tiếng Anh: [docs/feature/i18n.md](docs/feature/i18n.md). Sửa tài liệu thì sửa cả bản tiếng Anh (`docs/en/`, `*.en.md`).
- Thêm hoặc đổi lệnh: khai trong `cmd/kyuc/commands.go`, viết hướng dẫn ở `text_vi.go` và `text_en.go`, rồi `make docs-cli`. Lệnh xoá dữ liệu phải xem trước, chỉ làm thật khi có `--force`. Kết quả ra stdout, thông báo ra stderr.

## Issue

Lỗi ngoài phạm vi: `scripts/ship.sh issue "[bug] ..." "type:bug,area:<…>,P2" "<tái hiện, mong đợi, thực tế, file:dòng>"`. Area: ingest, search, store, sync, agents, cli, infra. Issue `status:needs-user` / `status:blocked`: không tự làm.
