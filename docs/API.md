# API

API để các ứng dụng giao tiếp với nhau.

Các loại API: REST, SOAP, GraphQL, gRPC, WebSocket.

- REST: thường dùng cho client (web, mobile) gọi vào server
- gRPC: thường dùng cho giao tiếp nội bộ giữa các service; nhanh, gọi hàm từ xa như gọi hàm local (che đi phần network), contract nghiêm ngặt qua file `.proto`; không gọi thử trực tiếp bằng trình duyệt như REST được

## RESTful API

- `GET`: lấy dữ liệu
- `POST`: gửi dữ liệu để tạo mới tài nguyên
- `PUT`: thay thế toàn bộ tài nguyên (chưa có thì có thể tạo mới)
- `PATCH`: cập nhật một phần tài nguyên
- `DELETE`: xóa tài nguyên

## HTTP status code

2xx – thành công:

- `200 OK`: thành công
- `201 Created`: đã tạo mới tài nguyên
- `204 No Content`: thành công, không trả về dữ liệu (thường dùng cho `DELETE`)

4xx – lỗi phía client:

- `400 Bad Request`: thiếu param, request sai định dạng hoặc dữ liệu không hợp lệ
- `401 Unauthorized`: chưa xác thực (chưa đăng nhập, thiếu hoặc sai token)
- `403 Forbidden`: đã xác thực nhưng không có quyền
- `404 Not Found`: không tìm thấy tài nguyên
- `405 Method Not Allowed`: sai phương thức (ví dụ gọi `POST` vào endpoint chỉ nhận `GET`)

5xx – lỗi phía server:

- `500 Internal Server Error`: lỗi không xác định ở server (bug, crash, thiếu env)
- `503 Service Unavailable`: server tạm thời không phục vụ được (bảo trì, quá tải)

## JSON

JSON object: một object chứa thông tin dạng key–value (thường là response khi lấy theo id).

```json
{
  "userId": 1,
  "name": "abc",
  "address": {
    "city": "hcm",
    "street": "44"
  }
}
```

JSON array: mảng chứa nhiều phần tử, thường là nhiều object (response khi lấy danh sách).

```json
[
  {
    "id": 1,
    "name": "abc"
  },
  {
    "id": 2,
    "name": "xyz"
  }
]
```