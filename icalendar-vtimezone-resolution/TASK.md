# Task: icalendar — DATE-TIME với TZID theo đúng RFC 5545 ở mọi provider và mọi VTIMEZONE

- Repo: https://github.com/PyCalendar/icalendar (BSD-2-Clause, 1198 stars, commit gần nhất 2026-12-08; không phải fork)
- Commit: `452c298ac7c88635300bc9878a8738f39665b23a`
- Issue URL: (để trống, issue tự viết trong `ISSUE.md`)
- Slot (`slots.sh usable`, kiểm 2026-12-09): toàn platform 0/50, của mình 0/12. `slots.sh need PyCalendar/icalendar` không in gì (còn hạn, coordinator kiểm 2026-12-09).
- Title: Fix DATE-TIME values with a TZID resolving to different instants per timezone provider and VTIMEZONE
- Ngôn ngữ: Python. Category: Bug Fix (`bug_fix` trong `task.json`)
- Challenge ID: (chưa tạo: `shipd problems create` 2026-12-09 trả "Server Error", Request ID 3d441d5238933d50; không có trong `problems list`)
- Mode: A, Round 1. Ý tưởng chọn từ vòng research (người dùng chọn Idea 1).
- Description: viết tiếng Việt (`description_vi.md`) rồi **dịch tay** sang tiếng Anh (`description.md`) theo cho phép của người dùng (không dùng `make_description.py`). 322 từ (337 tính cả title), 3 đoạn, không URL/list/code block.

## Description (tiếng Anh)

I read calendars from many sources: some use standard TZIDs such as `America/New_York`, others come with their own VTIMEZONE and a made-up TZID. The same DTSTART with a TZID gives `event.start` values that point to different instants when I switch between `icalendar.use_zoneinfo()` and `icalendar.use_pytz()`, or when the zone comes from a VTIMEZONE instead of a standard name. For example, with zoneinfo, 02:30 inside the spring-forward gap of a custom VTIMEZONE gets the summer offset, and with pytz, `TZID=America/New_York:20071104T013000` (the example from RFC 5545) comes out as -05:00 instead of -04:00.

Please make a local time with a TZID always refer to the instant that RFC 5545 section 3.3.5 defines, in the same way with both providers: a time that occurs twice is the first occurrence, and a time that does not exist uses the offset from before the gap. In a VTIMEZONE, each STANDARD or DAYLIGHT changes the offset at its DTSTART, at every instance of its RRULE and at every RDATE, also when it has both an RRULE and RDATEs. DTSTART and RDATE are local times before the change (in TZOFFSETFROM), while the UNTIL of the RRULE is in UTC, and a change that falls exactly on UNTIL still counts. For example, a +01:00/+02:00 zone with `UNTIL=20050327T010000Z` is still at +02:00 in summer 2005.

Converting a UTC instant into such a zone with `astimezone` must give the right local time and offset. With zoneinfo, the second occurrence of a repeated time has `fold=1`, and `fold=1` on a repeated time gives the offset after the change. Writing the calendar and reading it back keeps the TZID and the local time and gives the same instant; pickling or deep-copying these datetimes keeps the instant too. VTIMEZONEs that icalendar generates itself, for example with `Timezone.from_tzid`, must write their changes by the same rule, so that under a different TZID every local time still resolves to the same instant as the original zone in zoneinfo.

## Kiểm tra trùng (2026-12-09)

| # | Kiểm tra | Từ khóa / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code đã có | `code_check.sh`: tzical, fix_rrule_until, "utcoffset before the gap", "first occurrence" | chưa có: zoneinfo dựng tz custom bằng `dateutil.tz.tzical`; pytz dùng `get_transitions`; không chỗ nào xử lý RFC 5545 §3.3.5 | `timezone/zoneinfo.py:115-121` `tzical(file).get()`; `cal/timezone.py:100-122` nhánh `if RRULE / elif RDATE`; `timezone/pytz.py:34-38` `tz.localize(dt)` mặc định `is_dst=False` |
| 2 | từng bị gỡ | commit thêm/gỡ tzical | không gỡ có chủ đích | 345b96cd, b75be658 chỉ refactor |
| 3 | PR theo từ khóa | `dup_search.sh`: "VTIMEZONE RDATE", tzical, 2038, "VTIMEZONE RRULE", "custom timezone", fold, "ambiguous time", "nonexistent time", "DST gap", "first occurrence", "UNTIL VTIMEZONE", to_tz, create_timezone | không PR nào làm việc này | liên quan nhưng khác: #2047 (mở, chặn RRULE không YEARLY, sửa `cal/timezone.py`), #2017/#1963/#2083 (cache TZP), #1755 (provider PyICU), #2219 (đóng, from_tzinfo dùng RRULE) |
| 4 | code PR khác | `pr_code_check.sh` trên `cal/timezone.py`, `timezone/zoneinfo.py`, `pytz.py`, `tzp.py`, grep `tzical\|_extract_offsets\|RDATE\|fold\|utcoffset` | không PR đổi cơ chế resolve; nhiều PR mở chạm cùng file (#2047, #2152, #2104, #2112, #2141 typing) | output pr_code_check (research 2026-12-09) |
| 5 | issue | #649 "zoneinfo lost localize DST logic" (mở, không PR); maintainer xác nhận "results are off" và trích RFC §3.3.5 | ủng hộ, không bác; task chỉ mô tả hành vi cuối, không hứa serialize `fold=1` | `issue_check.sh show 649`: không PR liên kết |
| 6 | quyết định thiết kế | Discussions | không có quyết định bác; #532 chỉ nói provider độc lập | — |
| 7 | hệ sinh thái | 572 fork, quét branch của 359 fork push từ 2026-03; recurring-ical-events 3.10, x-wr-timezone | không fork/branch nào về resolve VTIMEZONE/fold; sister package không có tzinfo từ VTIMEZONE | hit không liên quan: `shamsManna/vtimezone-rrule-transition-cap` (= #2047), `alhudz/tzid-cache-own-vtimezone` (= #2017) |
| 8 | project này | `grep -ril icalendar */TASK.md */*/TASK.md` | không có task khác trên repo | rỗng |

## Các tầng phải sửa (reference)

- `cal/timezone.py`: tính onset của STANDARD/DAYLIGHT = DTSTART ∪ RRULE ∪ RDATE (− EXDATE), UNTIL so theo UTC; `get_observances()` dùng chung cho cả hai provider; `from_tzinfo` ghi onset là giờ địa phương trước khi đổi (tìm thời điểm UTC của lần đổi bằng tìm nhị phân).
- `timezone/vtimezone.py` (mới): tzinfo PEP 495 dựng từ observance, danh sách transition UTC tính dần, `utcoffset/dst/tzname` theo `fold`, `fromutc` đặt `fold`, pickle qua VTIMEZONE.
- `timezone/zoneinfo.py`: thay `tzical` bằng tzinfo mới.
- `timezone/pytz.py`: `localize` theo RFC §3.3.5 (giờ lặp → lần đầu, giờ không tồn tại → offset trước khoảng nhảy); tz pytz dựng từ VTIMEZONE pickle được.
- `timezone/tzid.py`: nhận TZID của tzinfo mới khi ghi ra.
- `news/+vtimezone-rfc-5545.bugfix`.

## Hành vi test phủ (`src/icalendar/tests/test_vtimezone_resolution_ff4f57.py`, 9 test, mỗi test chạy cả zoneinfo và pytz)

- RRULE + RDATE cùng là onset (trước/sau RDATE, mùa đông, năm sau)
- UNTIL UTC tính cả onset rơi đúng UNTIL; UNTIL sớm hơn 1 giây thì loại onset đó
- giờ trong khoảng nhảy → offset trước khoảng nhảy (VTIMEZONE)
- giờ lặp → lần đầu (VTIMEZONE)
- ví dụ RFC 5545 §3.3.5 với `America/New_York` (tên chuẩn) và với VTIMEZONE ví dụ của §3.6.5 (năm 2008)
- VTIMEZONE sinh bởi `Timezone.from_tzid("Europe/Berlin")` đặt TZID khác: mọi giờ (mỗi 30 phút quanh hai ngày đổi giờ 2010) ra cùng thời điểm như `ZoneInfo("Europe/Berlin")`
- `astimezone` từ UTC vào múi giờ: lần thứ hai của giờ lặp, giờ sau khoảng nhảy; với zoneinfo `fold` 0/1 và `replace(fold=1)`
- ghi lịch rồi đọc lại: giữ `DTSTART;TZID=...:<giờ địa phương>`, cùng thời điểm
- pickle và deepcopy giữ thời điểm (cả hai provider)

Sửa test có sẵn trong `test.patch` (`test_issue_722_generate_vtimezone.py`): (1) nhánh pytz của `test_check_datetimes_around_transition_times` skip thêm 5 giờ địa phương nằm trong khoảng nhảy (Singapore 1981-12-31 23:34 và 23:59:59, Berlin 2024-03-31 02:00 và 02:59:59, New York 2025-03-09 02:00), theo đúng kiểu skip "PYTZ-TODO" có sẵn: test dùng `replace()` + `normalize()` (không phải `localize`), chỉ ra đúng khi onset mùa xuân bị ghi trễ 1 giờ; đổi sang `tzp.localize` thì fail ở base nên chọn skip; test mới `test_vtimezone_of_a_known_zone_resolves_like_zoneinfo` phủ lại các giờ này cho pytz; (2) bỏ assert "dateutil" trong repr class của tz custom (chi tiết cài đặt).

## Mệnh đề yêu cầu (~12)

1. TZID → thời điểm theo RFC §3.3.5, như nhau với cả hai provider; 2. giờ lặp → lần đầu; 3. giờ không tồn tại → offset trước khoảng nhảy; 4. onset = DTSTART + mọi RRULE + mọi RDATE, kể cả có cả hai; 5. DTSTART/RDATE là giờ địa phương theo TZOFFSETFROM; 6. UNTIL là UTC, tính cả onset đúng UNTIL; 7. `astimezone` ra đúng giờ và offset; 8. zoneinfo: lần thứ hai có `fold=1`; 9. `fold=1` cho offset sau khi đổi; 10. ghi/đọc lại giữ TZID, giờ địa phương, thời điểm; 11. pickle/deepcopy giữ thời điểm; 12. VTIMEZONE icalendar tự tạo theo cùng quy tắc (ra cùng thời điểm như múi giờ gốc).

## Ngoài phạm vi (cố ý)

- Giới hạn 2038 của pytz (tz pytz là danh sách transition hữu hạn).
- Giờ trước onset đầu tiên: test có sẵn (`test_transition_times_fiji`) chốt cách cũ (trạng thái của onset đầu tiên); reference giữ cách đó cho cả hai provider, description không nói, test mới không kiểm.
- Serialize datetime `fold=1` (#649): không hứa.
- RRULE không YEARLY gây chậm (#2047).

## Rủi ro

- Trùng vùng với issue #649 (mở, không PR) và PR mở #2047 trên `cal/timezone.py` (cơ chế khác).
- test.patch sửa 1 file test có sẵn (thêm skip pytz cho 5 giờ trong khoảng nhảy, bỏ 1 assert) — static gate WARN; Test Quality có thể nêu là làm yếu test có sẵn (MEDIUM).
- Độ khó: phần pytz `localize` và RRULE+RDATE nhỏ; phần sâu là tzinfo PEP 495 thay tzical (gap/fold/fromutc), UNTIL UTC, pickle cho tz pytz custom, và sửa `from_tzinfo` (onset mùa xuân) để không vỡ round trip. Reference: 6 file, +468/−46 dòng (~300 dòng code). Ước lượng run 300–600K; chưa rollout.
- Agent làm đúng sẽ thấy test có sẵn `test_check_datetimes_around_transition_times` (pytz, 5 giờ trong khoảng nhảy) và `test_dateutil_timezone_is_not_found_with_tzname` fail trong repo; bản trong test.patch đã sửa nên không bị phạt, nhưng agent có thể tốn thời gian hoặc sửa sai hướng.
