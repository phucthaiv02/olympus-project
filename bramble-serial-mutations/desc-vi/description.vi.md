Sửa gateway để các field của một mutation chạy lần lượt theo đúng thứ tự được viết trong query, kể cả khi chúng thuộc các service khác nhau.

Ví dụ service A có `incA: Int!`, service B có `incB: Int!`. Cả hai cùng tăng một bộ đếm chung bắt đầu từ 0 và trả về giá trị mới. Khi gửi `mutation { a1: incA b1: incB a2: incA }` qua gateway, kết quả phải luôn là `a1` bằng 1, `b1` bằng 2 và `a2` bằng 3.

Mỗi field của mutation chỉ được bắt đầu khi field đứng trước nó đã xong hoàn toàn. Field trước chỉ xong khi gateway đã lấy xong mọi dữ liệu cho kết quả của nó, kể cả dữ liệu từ service khác. Ví dụ mutation trả về một boundary object có field nằm ở service khác. Quy tắc này vẫn đúng khi hai field liền nhau thuộc cùng một service.

Nếu một field của mutation thất bại vì service của nó trả lỗi hoặc không gọi được, các field phía sau vẫn chạy theo thứ tự. Kết quả của chúng vẫn có trong response, cùng với lỗi đó.

Mutation nằm trong namespace (`@namespace`) cũng phải như vậy. Mọi field của mutation trong query, dù nằm ngay dưới `Mutation` hay trong các namespace lồng nhau, chạy lần lượt theo thứ tự xuất hiện trong query. Ví dụ với `mutation { ns { a1: incA b1: incB a2: incA } }`, trong đó `incA` và `incB` thuộc hai service khác nhau, kết quả phải là 1, 2 và 3.
