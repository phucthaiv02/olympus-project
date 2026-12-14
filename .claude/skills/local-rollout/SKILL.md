---
name: local-rollout
description: Chạy rollout ở local để ước lượng sequence length trước khi tốn token rollout trên platform, rồi đánh giá agent làm thế nào, có đủ sequence length không, và nên sửa description hay tìm task khác. Build Docker image từ Dockerfile của task, chạy Claude Code với model Sonnet trong image đó (giống harness claude_code của Vega), agent chỉ nhận repo tại commit và prompt như trên platform, auto-compact như harness. Tính sequence length theo định nghĩa của platform; chỉ PASS khi ≥ 500K. Dùng sau khi task đã pass prechecks và Scope Gate, khi người dùng nói "rollout local", "chạy thử agent", "ước lượng seq length", "sequence length", hoặc trước khi chạy rollout trên platform.
---

# Local rollout

Mục đích: biết trước task có đủ dài hay không (sequence length ≥ 500K) mà không tốn token rollout của platform. Toàn bộ chạy bằng script; người chạy chỉ đọc kết quả.

## Điều kiện

- Hoặc là task đã pass prechecks và Scope Gate trên platform (skill `platform-push`) trên đúng version hiện tại, hoặc là **rollout thử** ngay sau description v1, trước khi viết test và solution (xem `task-generator`, mục "Rollout thử trước"). Rollout không dùng test hay solution nên chạy được ở cả hai thời điểm.
- `<task-dir>/submission/` có `task.json`, `description.md`, `Dockerfile` (xem `../_shared/task-layout.md`). Có bản clone của repo (đầy đủ, chứa commit trong `task.json`).
- Docker đang chạy. Môi trường có `ANTHROPIC_API_KEY` hoặc `CLAUDE_CODE_OAUTH_TOKEN` (người dùng tự đặt; token tạo bằng `claude setup-token`). Script chỉ truyền tên biến vào container, không đọc hay in giá trị.

## Agent nhận gì

Giống một run Vega trên platform (harness `claude_code`):
- repo ở `/app` tại commit, trong **image duy nhất của task** (`_shared/task_image.sh`, cùng image với bước tự kiểm của task-generator và fp-check), chưa apply patch nào. Như trên platform: shallow clone đúng một commit, rồi commit `pre-agent baseline` lúc container khởi động, nên `git log` chỉ có hai commit và `git status` sạch;
- chạy bằng user `model` (uid 1000, `HOME=/home/model`); Claude Code không nằm trong image mà mount read-only từ volume `olympus-claude-code` ở `/opt/harness`;
- mạng: container nằm trong network nội bộ `olympus-rollout-int`, chỉ ra được `api.anthropic.com` qua proxy `olympus-egress` (`local-rollout/egress/`); host khác bị chặn, giống platform (proxy tới model gateway, host khác trả Forbidden). Request bị chặn ghi ở `egress.log`;
- prompt = `prompt_template.md` với `{{DESCRIPTION}}` thay bằng `description.md`;
- không có `test.patch`, `solution.patch`, `ISSUE.md` hay ghi chú nào của task;
- không có công cụ web;
- auto-compact theo mặc định của Claude Code.

Còn khác platform: phiên bản Claude Code (cài lại bằng `--update-harness`), và giới hạn CPU/RAM của container (platform chạy trên Modal, không rõ cấu hình). `--open-network` bỏ giới hạn mạng; chỉ dùng khi cần gỡ lỗi, và ghi rõ trong log nếu dùng.

**Đã đối chiếu với trajectory thật** (Vega, challenge kh720vmd… v1, lưu ở `platform-trajectories/llgo/`):
- Message đầu tiên agent nhận giống hệt `description.md`, không có lớp bọc nào. Vì vậy `prompt_template.md` chỉ là `{{DESCRIPTION}}` (đã đánh dấu `.verified`).
- Agent chạy trong `/app`, dùng Bash/Read/Write/Edit, không có web. Run đó kéo dài 100 phút, 246 request, và không compact dù context lên tới 575K. Vậy Vega dùng context 1M, nên rollout mặc định là `--model "sonnet[1m]"`; compact chỉ xảy ra gần 1M.
- `seqlen.js` chạy trên trajectory đó cho 576.092, đúng bằng `sequence_length` của platform (rule `window_peaks_2026_11b`: mỗi request tính `prompt_tokens + completion_tokens`, lấy đỉnh của từng cửa sổ giữa các lần compact rồi cộng lại).
- Orion (harness `codex_cli`, cùng task, run giải được): prompt người dùng cũng giống hệt description. Harness có system prompt riêng, mở đầu bằng câu báo không có người trong phiên, phải làm ngay không hỏi lại. Run đó 33 phút, 138 request, compact ở khoảng 232K context → 2 cửa sổ 242.926 + 198.364 = 441.290 (khớp `seqlen.js`). Vì Orion compact quanh 240K, mọi run Orion ≥ 256K đều phải có ít nhất một lần compact.
- Muốn kiểm lại khi platform đổi: `shipd runs download <id> --run <runId> --artifact trajectory -d <dir>`, rồi `node scripts/seqlen.js <dir>/<runId>/trajectory.json` và `node scripts/capture_prompt.js <trajectory> <description.md>`.

## Chạy

```bash
bash .claude/skills/local-rollout/scripts/rollout.sh <task-dir> <repo-clone> [--model "sonnet[1m]"] [--timeout-min 180] [--threshold 500000]
```

Script làm theo thứ tự:
1. Lấy image của task bằng `_shared/task_image.sh`: dùng lại nếu Dockerfile, commit và base image không đổi, ngược lại build mới.
2. Đảm bảo có volume Claude Code, network nội bộ và proxy; tạo user `model`, commit `pre-agent baseline`.
3. Chạy `claude -p --model "sonnet[1m]"` bằng user `model` và lưu `stream.jsonl`.
4. Lưu thay đổi của agent vào `workspace.diff`. Không chấm test: rollout local chỉ đo sequence length, pass hay fail là việc của rollout trên platform.
5. Tính sequence length bằng `seqlen.js`: trong mỗi đoạn giữa hai lần compact, lấy request lớn nhất (prompt cộng output), rồi cộng các đoạn lại, đúng như cách platform tính.

Kết quả nằm ở `<task-dir>/rollouts/<thời-điểm>/`; xem `summary.txt`, `seqlen.json`, `image.json` (image đã dùng) và `egress.log`. Một run có thể mất tới 3 giờ, nên chạy nền (`run_in_background`) và chờ thông báo.

## Đánh giá sau rollout

Rollout local chỉ trả lời một câu: task có đủ sequence length không. Không xét agent giải đúng hay sai, vì Sonnet không phải Orion; pass hay fail để rollout trên platform quyết định.

Ghi đánh giá vào `<run>/evaluation.md`, dựa trên:
- `analysis.md`: con số, diễn tiến theo 8 đoạn, file agent sửa, lỗi môi trường, lời cuối và các tín hiệu;
- `workspace.diff`: agent đã làm tới đâu;
- `stream.jsonl`, khi cần đọc kỹ một đoạn.

### 1. Agent dùng sequence length vào đâu

- **Phân bố công sức:** đọc hiểu, sửa, build, chạy thử, mỗi phần chiếm bao nhiêu và theo thứ tự nào (phần "Diễn tiến").
- **Lý do dừng:**
  - tự cho là xong (`STOPPED_EARLY` nếu chưa tới ngưỡng);
  - bị cắt (`CUT`);
  - bế tắc (`LOOP`).
- **Phạm vi thay đổi:** agent sửa bao nhiêu file, ở những phần nào của repo (`NARROW` nếu quá ít). So với `solution.patch` để xem agent có bỏ qua cả một phần việc mà vẫn dừng không.
- **Đường tắt:** agent có tìm được code có sẵn để chép theo, làm việc ngắn đi nhiều không?
- **Con số bị thổi lên:** có phần nào đến từ lỗi môi trường, cài gói, lặp vô ích hay build/test quá chậm không (`ENV`, `LOOP`)? Phần đó không tính là độ dài thật của task.

### 2. Có đủ sequence length không

- **Đạt** khi ≥ 500K và con số do chính task tạo ra.
- **Bị thổi lên:** nếu con số chỉ đạt nhờ môi trường hoặc lặp vô ích, sửa Dockerfile rồi chạy lại.
- **Sát ngưỡng:** rollout local giống Vega (context 1M), còn Orion compact quanh 240K, và trên cùng một task Orion thường ngắn hơn (llgo: 441K so với 576K). Con số từ 500K đến khoảng 600K là sát ngưỡng: chạy thêm một rollout xem có ổn định không.
- **Run bị cắt hoặc bế tắc** ở chỗ không liên quan đến task: chạy lại trước khi kết luận.

### 3. Sửa description hay tìm task khác

| Sequence length và diễn tiến | Làm gì |
|---|---|
| ≥ 500K, con số do task tạo ra | PASS: sang build image và quality checks trên platform |
| ≥ 500K nhưng do môi trường hoặc lặp vô ích | sửa Dockerfile, chạy lại |
| < 250K | **tìm task khác** (Mode A): quá xa ngưỡng, viết lại câu chữ không đủ |
| < 500K, agent đi tắt nhờ code có sẵn trong repo | **tìm task khác** (Mode A), và ghi chỗ code đó vào kiểm trùng của `task-generator` |
| < 500K, ý tưởng vốn nhỏ: phạm vi hẹp, không đào sâu được mà vẫn giữ một mục đích | **tìm task khác** (Mode A) |
| 250K–500K, agent làm đúng phạm vi nhưng phạm vi đó nhỏ, và chính thay đổi đó còn chỗ đào sâu (ngữ nghĩa chặt hơn, trường hợp biên, những đường đi khác tính năng phải xử lý) | **sửa description** (Mode B): ghi rõ chỗ nào đào sâu được, kèm test và solution tương ứng |
| 250K–500K, agent dừng sớm vì bỏ qua một phần việc mà description chỉ ngầm nói | **sửa description** (Mode B): viết rõ phần đó, rồi chạy lại rollout |

Không được kéo dài task bằng cách:
- gộp thêm thay đổi không liên quan;
- bắt làm việc thừa;
- viết mơ hồ để agent phải đoán.

Platform coi những cách này là hack sequence length.

### Ghi log

Ghi entry "Local rollout" vào `CHECK-LOG.md`, gồm:
- model;
- sequence length, cửa sổ, số lần compact, chi phí;
- đường dẫn thư mục run;
- tóm tắt ba phần ở trên. Mỗi finding có mức độ và một dòng bằng chứng (tín hiệu trong `analysis.md`, đoạn diễn tiến, hoặc file trong `workspace.diff`);
- Result (PASS/FAIL);
- Next: sang platform, chạy lại, sửa Dockerfile, Mode B hoặc Mode A.

Khi quay về `task-generator`, đưa kèm `evaluation.md`: Mode B cần biết chỗ nào đào sâu được, Mode A cần biết vì sao ý tưởng bị bỏ.
