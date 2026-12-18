# Brief chung cho agent tạo task pilot (đêm 2026-12-18)

Project: `C:/Users/phuct/Desktop/olympus-project` (Windows, Git Bash + PowerShell). Viết mọi thứ bằng tiếng Việt, trừ `description.md` (tiếng Anh, dịch bằng script).

## Việc cần làm

Tạo **một** task pilot mới theo skill `task-generator`, Mode A, trên repo được giao, rồi **dừng trước rollout**. Đọc toàn bộ `.claude/skills/task-generator/SKILL.md` trước khi làm, nhất là: "Dạng ý tưởng cần tìm (khuôn int128)" P1–P4, cổng G1–G15, bảng bài học, "Viết description", "Rollout thử trước". Task mẫu đã được chấp nhận (int128): `recovered/llgo-link-type/` (description, solution, test, Dockerfile). Đọc nó trước.

1. Clone repo đầy đủ vào `<task-dir>/<tên-repo>` bằng `git clone -c core.autocrlf=false`, pin commit mới nhất của nhánh mặc định (SHA 40 ký tự).
2. Đọc code, tìm 2–4 ý tưởng, chấm P1–P4 và G1–G15 cho từng cái, kiểm trùng 8 bước (script trong `.claude/skills/task-generator/scripts/`: `code_check.sh`, `dup_search.sh`, `pr_code_check.sh`, `issue_check.sh`; cần `gh`). Chỉ chọn ý tưởng qua G13–G15. Ghi `ideation-report.md`.
3. Với ý tưởng tốt nhất, ghi: `TASK.md` (theo mục Output của skill), `ISSUE.md`, `description_vi.md`, `description.md` (chạy `uv run --no-project .claude/skills/task-generator/scripts/make_description.py <task-dir>/description_vi.md --out <task-dir>/description.md --title "<title>"`, rồi đọc lại bản tiếng Anh), `task.json` (mẫu: `llgo-c-bitfields/task.json`; mã viết thường `go`/`python`, `feature_request`/`bugfix`, `"testOutputMode": "junit_xml"`), `Dockerfile` **đầy đủ** để build và chạy test offline (xem các Dockerfile có sẵn cùng ngôn ngữ trong project, ví dụ `llgo-c-bitfields/Dockerfile`, `jpype-generic-conversions/Dockerfile`, `gopherjs-runtime-errors/Dockerfile`; base image `olympus-base-*` như các task đó). Description v1 **không có** đoạn loại trừ. Không viết test hay solution.
4. Build image: `bash .claude/skills/_shared/task_image.sh <task-dir>` (in ra tag). Rồi kiểm nhanh trong image rằng repo build được và một vòng thử (build + chạy một chương trình hay một test nhỏ) chạy được, đo thời gian một vòng (G14). Chạy container với `--memory 1200m --cpus 2`: máy đang có 2 rollout chạy, Docker VM chỉ ~3,7 GB. Xoá container của mình sau khi xong. **Build image với song song thấp** (`-j 1`, Maven `-T 1`, `MAKEFLAGS=-j1`): lúc 02:31 nhiều bản build cùng lúc làm Docker engine trả 500 vài phút và cắt cả hai rollout đang chạy. Không đụng container nào khác (`rollout-*`, `olympus-egress`, container của llgo-c-union).
5. Ghi `CHECK-LOG.md` (header theo `.claude/skills/quality-check/references/severity-and-log.md`, xem mẫu `llgo-c-bitfields/CHECK-LOG.md`): entry R1 `task-generator (Mode A, pilot)`, Result, findings có mức độ và bằng chứng, Next: rollout thử.

## Không được làm

- Không chạy rollout (người điều phối xếp hàng rollout). Không push lên platform, không chạy `shipd`. Không đăng gì lên GitHub.
- Không sửa file trong `.claude/` (skill, script). Không sửa thư mục task khác.
- Không commit git.
- Host Windows chặn binary của `go test`: chạy Go trong Docker. Python trên host chạy bằng `uv run`.

## Hạn

Xong trước 04:15 (giờ máy). Nếu không có ý tưởng nào qua G13–G15 trên repo này, dừng sớm và báo lý do (đừng ép một ý tưởng yếu).

## Trả về (ngắn, ≤ 40 dòng)

Thư mục task; title; ý tưởng một câu; P1 (số ngữ cảnh), P2 (oracle), P3 (thời gian một vòng đo được), P4 (≥ 3 chỗ bản đầu sai); kết quả kiểm trùng; image tag; đường dẫn clone; rủi ro chính; có sẵn sàng rollout không.
