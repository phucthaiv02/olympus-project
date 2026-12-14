# Bố cục thư mục task

```
tasks/
  draft/<slug>/       task đang làm
  accepted/<slug>/    task đã nộp và được chấp nhận
  rejected/<slug>/    task bị bỏ (Mode A, Scope Gate drop, không đạt ngưỡng, ...)
```

Một task `tasks/<trạng-thái>/<slug>/`:

- `README.md`: thông tin task (repo, commit, ngôn ngữ, category, Challenge ID, trạng thái, ghi chú).
- `submission/`: bộ file push lên platform, đúng tên CLI `shipd` đọc: `task.json`, `description.md`, `Dockerfile`, `test.patch`, `solution.patch`, cùng `README.md` ghi các phiên bản đang nằm trong đó và ngày push (`- Pushed: no` nếu chưa push). Mọi script của skill đọc 5 file này từ `submission/`; `shipd problems create|push -d <task>/submission`.
- `version/`: mọi phiên bản của 4 file, đánh số:
  - `dockerfile/vN.Dockerfile`, `description/vN.md`: N = 1, 2, ... theo thứ tự;
  - `test/vX.Y.Z.patch`, `solution/vX.Y.Z.patch`: X = phiên bản Dockerfile, Y = phiên bản description đi cùng, Z = lần sửa thứ mấy trong cặp (X, Y). Test và solution đánh số riêng;
  - `MAPPING.md`: tên file cũ (trong CHECK-LOG trước 2026-12-14) ứng với phiên bản mới nào;
  - `<kind>/other/`: bản hỏng hoặc bản thử không đánh số.
- `ISSUE.md`, `TASK.md`, `CHECK-LOG.md`, `desc-vi/` (description tiếng Việt), `checks/`, `rollouts/`, `runs/`, `work/`, `image.json`, bản clone upstream (bị ignore): giữ ở gốc thư mục task.

Không sửa file trong `version/` sau khi đã lưu. Làm phiên bản mới bằng `.claude/skills/_shared/version.sh`:

```bash
V=.claude/skills/_shared/version.sh
bash $V save   <task> description work/description.md          # -> v6 (bản trùng bản mới nhất thì không lưu lại)
bash $V save   <task> test work/test.patch [--on 2.6]           # -> v2.6.1; mặc định X.Y lấy từ submission/README.md
bash $V stage  <task> --description v6 --test v2.6.1            # chép vào submission/, đánh dấu Pushed: no
bash $V pushed <task> <platform-version-id>                     # sau shipd create/push
bash $V list   <task>
```

Đổi Dockerfile hoặc description thì test và solution đi cùng phải lưu lại dưới X.Y mới, kể cả khi nội dung không đổi. Trong CHECK-LOG, ghi version theo dạng `D2 / desc v6 / test v2.6.1 / sol v2.6.1`.

Đổi trạng thái task (draft → accepted / rejected) thì `git mv` cả thư mục và sửa dòng trạng thái trong `README.md` của task và trong bảng task ở `README.md` gốc repo.
