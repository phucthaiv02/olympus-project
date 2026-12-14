Hãy cho gateway hỗ trợ `@defer` trên inline fragment và fragment spread của query, kể cả hai tham số `label` và `if`.

Khi client gửi POST JSON với header `Accept` có `multipart/mixed`, gateway trả về một response `multipart/mixed`. Phần đầu tiên là `{"data": ..., "hasNext": true}` chứa mọi thứ trừ các fragment bị defer, và phải được gửi ngay, không chờ các request xuống service chỉ dùng để lấy field của fragment bị defer. Ví dụ với `movies { title ... @defer(label: "r") { rating } }`, trong đó `rating` nằm ở một service khác, phần đầu là `{"data":{"movies":[{"title":"Alien"},{"title":"Heat"}]},"hasNext":true}`.

Mỗi phần sau có dạng `{"incremental": [...], "hasNext": ...}`. Mỗi phần tử trong `incremental` ứng với một fragment bị defer trên một object (mỗi phần tử của một list là một object riêng) và gồm `data` chỉ có các field của fragment đó, `path` là dãy response key (alias nếu có) và chỉ số list dẫn tới object, và `label` khi fragment có label. Với ví dụ trên client nhận `{"data":{"rating":9},"path":["movies",0],"label":"r"}` và một phần tử tương tự cho `["movies",1]`. Phần cuối cùng có `"hasNext": false`. Thứ tự các phần tử và cách chúng được gom vào từng phần không cố định.

Field trong fragment bị defer có thể thuộc service khác, thuộc chính service đã trả object cha (kể cả khi object đó không phải boundary type), hoặc phải đi qua thêm một boundary type nữa mới tới được; cả ba trường hợp đều phải hoạt động. Fragment có `if: false` thì không bị defer và các field của nó nằm trong phần đầu.

Lỗi từ service khi lấy field bị defer chỉ xuất hiện trong `errors` của các phần tử thuộc fragment đó, không bao giờ ở phần đầu. Nếu một field non-null bị null và null lan tới object của fragment thì `data` của phần tử đó là `null` và phần tử có lỗi tương ứng, còn phần đầu không bị ảnh hưởng.

Request không có `multipart/mixed` trong `Accept` vẫn nhận một response JSON bình thường với đầy đủ mọi field. Gateway không bao giờ gửi `@defer` xuống các service.
